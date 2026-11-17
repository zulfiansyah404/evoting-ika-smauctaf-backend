package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	BallotQueueKey   = "ballot:queue"
	FeedbackQueueKey = "feedback:queue"

	defaultBatchWindow   = 10 * time.Second
	defaultBatchMaxItems = 50
	defaultMinJitterMs   = 500
	defaultMaxJitterMs   = 3000
	timestampBucket      = 5 * time.Minute
)

// BallotJob merepresentasikan payload suara di Redis tanpa menyertakan identitas voter
type BallotJob struct {
	ElectionID  string `json:"election_id"`
	QuestionID  string `json:"question_id"`
	CandidateID string `json:"candidate_id"`
	BatchID     string `json:"batch_id"`
	ReceiptCode string `json:"receipt_code"`
	Signature   string `json:"signature"`
}

// FeedbackJob merepresentasikan payload kritik & saran anonim di Redis tanpa identitas voter
type FeedbackJob struct {
	ElectionID string `json:"election_id"`
	Content    string `json:"content"`
	Signature  string `json:"signature"`
}

type VoteItem struct {
	QuestionID  string `json:"question_id"`
	CandidateID string `json:"candidate_id"`
}

type BallotService struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewBallotService(db *gorm.DB, rdb *redis.Client) *BallotService {
	return &BallotService{DB: db, Redis: rdb}
}

// CastVote memvalidasi voter, mencatat VoterLog (Solusi 3), lalu meng-enqueue BallotJob anonim (Solusi 1)
func (s *BallotService) CastVote(ctx context.Context, userID, electionID, candidateID string) (string, error) {
	// Wrapper untuk backward compatibility
	return s.CastMultiVote(ctx, userID, electionID, []VoteItem{{CandidateID: candidateID}}, "")
}

// CastMultiVote mendukung voting banyak pertanyaan sekaligus + kritik dan saran anonim
func (s *BallotService) CastMultiVote(ctx context.Context, userID, electionID string, votes []VoteItem, feedback string) (string, error) {
	var user models.User
	if err := s.DB.WithContext(ctx).Preload("Batch").First(&user, "id = ?", userID).Error; err != nil {
		return "", err
	}
	if user.Role == "admin" || user.Role == "operator" {
		return "", errors.New("petugas (admin/operator) tidak dapat melakukan voting")
	}
	if user.IDBatch == nil || strings.TrimSpace(*user.IDBatch) == "" {
		return "", errors.New("user belum memiliki batch")
	}

	var election models.Election
	if err := s.DB.WithContext(ctx).First(&election, "id = ?", electionID).Error; err != nil {
		return "", err
	}

	if election.Status != models.ElectionStatusActive {
		if election.Status == models.ElectionStatusComplete {
			return "", errors.New("pemilihan telah selesai dan ditutup")
		}
		return "", errors.New("pemilihan tidak aktif")
	}

	now := time.Now().UTC()
	if now.Before(election.StartTime.UTC()) {
		return "", errors.New("pemilihan belum dimulai")
	}
	if now.After(election.EndTime.UTC()) {
		return "", errors.New("batas waktu pemilihan telah berakhir")
	}

	var existingLog models.VoterLog
	err := s.DB.WithContext(ctx).
		Where("user_id = ? AND election_id = ?", userID, electionID).
		First(&existingLog).Error
	if err == nil {
		return "", errors.New("user sudah melakukan voting pada pemilihan ini")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	// Ambil pertanyaan-pertanyaan yang terdaftar di pemilihan ini
	var allQuestions []models.Question
	if err := s.DB.WithContext(ctx).Where("id_election = ?", electionID).Find(&allQuestions).Error; err != nil {
		return "", err
	}

	normalizedVotes, err := normalizeAndValidateVotes(votes, allQuestions, func(candidateID string) (*models.Candidate, error) {
		var cand models.Candidate
		if err := s.DB.WithContext(ctx).Where("id = ? AND id_election = ?", candidateID, electionID).First(&cand).Error; err != nil {
			return nil, fmt.Errorf("kandidat/opsi %s tidak valid pada pemilihan ini", candidateID)
		}
		return &cand, nil
	})
	if err != nil {
		return "", err
	}

	receiptCode, err := GenerateReceiptCode()
	if err != nil {
		return "", err
	}

	// Siapkan seluruh payload Redis sebelum menulis VoterLog / menyentuh Redis
	serializedJobs := make([]interface{}, 0, len(normalizedVotes))
	for _, v := range normalizedVotes {
		itemReceiptCode := DeriveItemReceiptCode(receiptCode, v.QuestionID)
		signature := SignBallotJob(electionID, v.QuestionID, v.CandidateID, *user.IDBatch, itemReceiptCode)
		job := BallotJob{
			ElectionID:  electionID,
			QuestionID:  v.QuestionID,
			CandidateID: v.CandidateID,
			BatchID:     *user.IDBatch,
			ReceiptCode: itemReceiptCode,
			Signature:   signature,
		}
		payload, err := json.Marshal(job)
		if err != nil {
			return "", fmt.Errorf("gagal menyiapkan payload ballot: %w", err)
		}
		serializedJobs = append(serializedJobs, payload)
	}

	var serializedFeedback []byte
	cleanFeedback := strings.TrimSpace(feedback)
	if cleanFeedback != "" && election.EnableFeedback {
		fbJob := FeedbackJob{
			ElectionID: electionID,
			Content:    cleanFeedback,
			Signature:  SignFeedbackJob(electionID, cleanFeedback),
		}
		serializedFeedback, err = json.Marshal(fbJob)
		if err != nil {
			return "", fmt.Errorf("gagal menyiapkan payload kritik dan saran: %w", err)
		}
	}

	// Catat hak suara voter ke VoterLog dengan timestamp kasar untuk memutus korelasi waktu
	voterLog := models.VoterLog{
		UserID:     userID,
		ElectionID: electionID,
		VotedAt:    truncateTimestamp(time.Now().UTC()),
	}
	if err := s.DB.WithContext(ctx).Create(&voterLog).Error; err != nil {
		if strings.Contains(err.Error(), "idx_user_election") || strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			return "", errors.New("user sudah melakukan voting pada pemilihan ini")
		}
		return "", fmt.Errorf("gagal mencatat status pemilih: %w", err)
	}

	// Enqueue seluruh ballot, update counter Redis, dan antrekan feedback secara atomik via TxPipeline
	statsKey := fmt.Sprintf("election:%s:stats", electionID)
	pipe := s.Redis.TxPipeline()
	pipe.RPush(ctx, BallotQueueKey, serializedJobs...)
	for _, v := range normalizedVotes {
		candField := fmt.Sprintf("candidate:%s", v.CandidateID)
		pipe.HIncrBy(ctx, statsKey, candField, 1)
	}
	if len(serializedFeedback) > 0 {
		pipe.RPush(ctx, FeedbackQueueKey, serializedFeedback)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		_ = s.DB.WithContext(ctx).Where("user_id = ? AND election_id = ?", userID, electionID).Delete(&models.VoterLog{}).Error
		return "", fmt.Errorf("gagal mengirim ballot ke antrean: %w", err)
	}

	return receiptCode, nil
}

// normalizeAndValidateVotes memvalidasi kecocokan kandidat-pertanyaan, menolak duplikasi QuestionID, dan memastikan pertanyaan wajib terjawab.
func normalizeAndValidateVotes(
	votes []VoteItem,
	allQuestions []models.Question,
	lookupCandidate func(candidateID string) (*models.Candidate, error),
) ([]VoteItem, error) {
	questionMap := make(map[string]models.Question, len(allQuestions))
	for _, q := range allQuestions {
		questionMap[q.ID] = q
	}

	normalizedVotes := make([]VoteItem, 0, len(votes))
	answeredQuestions := make(map[string]bool)

	for _, v := range votes {
		candID := strings.TrimSpace(v.CandidateID)
		if candID == "" {
			continue
		}
		reqQID := strings.TrimSpace(v.QuestionID)

		cand, err := lookupCandidate(candID)
		if err != nil {
			return nil, err
		}

		var qID string
		if cand.IDQuestion != nil && strings.TrimSpace(*cand.IDQuestion) != "" {
			candQID := strings.TrimSpace(*cand.IDQuestion)
			if reqQID != "" && reqQID != candQID {
				return nil, fmt.Errorf("kandidat %s tidak termasuk dalam pertanyaan %s", candID, reqQID)
			}
			qID = candQID
		} else if len(allQuestions) > 0 {
			if reqQID != "" {
				return nil, fmt.Errorf("kandidat %s tidak terikat pada pertanyaan %s", candID, reqQID)
			}
			if len(allQuestions) == 1 {
				qID = allQuestions[0].ID
			} else {
				return nil, fmt.Errorf("kandidat %s tidak memiliki pertanyaan yang valid", candID)
			}
		} else if reqQID != "" {
			return nil, fmt.Errorf("pertanyaan %s tidak ditemukan pada pemilihan ini", reqQID)
		}

		if qID != "" {
			if _, ok := questionMap[qID]; !ok {
				return nil, fmt.Errorf("pertanyaan %s tidak valid pada pemilihan ini", qID)
			}
		}

		seenKey := qID
		if seenKey == "" {
			seenKey = "__no_question__"
		}
		if answeredQuestions[seenKey] {
			return nil, errors.New("duplikasi suara untuk pertanyaan yang sama tidak diizinkan")
		}
		answeredQuestions[seenKey] = true

		normalizedVotes = append(normalizedVotes, VoteItem{
			QuestionID:  qID,
			CandidateID: candID,
		})
	}

	if len(normalizedVotes) == 0 {
		return nil, errors.New("minimal satu pilihan suara harus ditentukan")
	}

	for _, q := range allQuestions {
		if q.IsRequired && !answeredQuestions[q.ID] {
			return nil, fmt.Errorf("pertanyaan '%s' wajib dijawab", q.Title)
		}
	}

	return normalizedVotes, nil
}

func (s *BallotService) Enqueue(ctx context.Context, job BallotJob) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return s.Redis.RPush(ctx, BallotQueueKey, payload).Err()
}

func (s *BallotService) RunWorker(ctx context.Context) error {
	log.Printf("ballot worker started, listening on %s", BallotQueueKey)
	return s.runQueueWorker(ctx, BallotQueueKey, func(raw []byte) error {
		var job BallotJob
		if err := json.Unmarshal(raw, &job); err != nil {
			return fmt.Errorf("invalid ballot payload: %w", err)
		}
		if err := s.ProcessJob(ctx, job); err != nil {
			return fmt.Errorf("failed processing receipt %s: %w", job.ReceiptCode, err)
		}
		log.Printf("ballot persisted successfully for receipt %s", job.ReceiptCode)
		return nil
	})
}

// RunFeedbackWorker memproses antrean kritik & saran secara asinkron dengan batching, shuffle, dan jitter.
func (s *BallotService) RunFeedbackWorker(ctx context.Context) error {
	log.Printf("feedback worker started, listening on %s", FeedbackQueueKey)
	return s.runQueueWorker(ctx, FeedbackQueueKey, func(raw []byte) error {
		var job FeedbackJob
		if err := json.Unmarshal(raw, &job); err != nil {
			return fmt.Errorf("invalid feedback payload: %w", err)
		}
		if err := s.ProcessFeedbackJob(ctx, job); err != nil {
			return fmt.Errorf("failed processing feedback for election %s: %w", job.ElectionID, err)
		}
		return nil
	})
}

func (s *BallotService) runQueueWorker(ctx context.Context, queueKey string, process func([]byte) error) error {
	minJitter, maxJitter := getWorkerJitterBounds()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		items, err := s.popBatch(ctx, queueKey, defaultBatchMaxItems, defaultBatchWindow)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			log.Printf("worker (%s) redis error: %v", queueKey, err)
			continue
		}
		if len(items) == 0 {
			continue
		}

		// Acak urutan (Crypto Shuffle) seluruh job di batch ini
		cryptoShuffle(items)

		// Proses job yang sudah diacak dengan jeda waktu acak (timing jitter)
		for _, raw := range items {
			jitterMs := getRandomJitter(minJitter, maxJitter)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(jitterMs) * time.Millisecond):
			}

			if err := process(raw); err != nil {
				log.Printf("worker (%s) %v", queueKey, err)
			}
		}
	}
}

// popBatch mengumpulkan hingga maxItems item dalam satu jendela waktu total (tidak di-reset per item).
func (s *BallotService) popBatch(ctx context.Context, queueKey string, maxItems int, window time.Duration) ([][]byte, error) {
	items := make([][]byte, 0, maxItems)
	deadline := time.Now().Add(window)

	for i := 0; i < maxItems; i++ {
		remaining := time.Until(deadline)
		if i > 0 && remaining <= 0 {
			break
		}
		wait := window
		if i > 0 {
			wait = remaining
		}

		result, err := s.Redis.BLPop(ctx, wait, queueKey).Result()
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				if ctx.Err() != nil {
					return items, ctx.Err()
				}
				break
			}
			if errors.Is(err, redis.Nil) {
				break
			}
			return items, err
		}
		if len(result) < 2 {
			continue
		}
		items = append(items, []byte(result[1]))
	}

	return items, nil
}

func (s *BallotService) ProcessJob(ctx context.Context, job BallotJob) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var election models.Election
		if err := tx.First(&election, "id = ?", job.ElectionID).Error; err != nil {
			return err
		}

		var candidate models.Candidate
		if err := tx.Where("id = ? AND id_election = ?", job.CandidateID, job.ElectionID).First(&candidate).Error; err != nil {
			return err
		}

		if job.QuestionID != "" && candidate.IDQuestion != nil && *candidate.IDQuestion != job.QuestionID {
			return errors.New("kandidat tidak sesuai dengan pertanyaan pada ballot")
		}

		// Validasi integritas HMAC signature ballot
		expectedSig := SignBallotJob(job.ElectionID, job.QuestionID, job.CandidateID, job.BatchID, job.ReceiptCode)
		if !hmac.Equal([]byte(job.Signature), []byte(expectedSig)) {
			return errors.New("signature ballot tidak valid")
		}

		var questionIDPtr *string
		if job.QuestionID != "" {
			questionIDPtr = &job.QuestionID
		} else if candidate.IDQuestion != nil {
			questionIDPtr = candidate.IDQuestion
		}

		ballot := models.Ballot{
			ElectionID:  job.ElectionID,
			QuestionID:  questionIDPtr,
			CandidateID: job.CandidateID,
			BatchID:     job.BatchID,
			ReceiptCode: job.ReceiptCode,
			Signature:   job.Signature,
			CreatedAt:   truncateTimestamp(time.Now().UTC()),
		}
		if err := tx.Create(&ballot).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *BallotService) ProcessFeedbackJob(ctx context.Context, job FeedbackJob) error {
	expectedSig := SignFeedbackJob(job.ElectionID, job.Content)
	if !hmac.Equal([]byte(job.Signature), []byte(expectedSig)) {
		return errors.New("signature feedback tidak valid")
	}

	fb := models.Feedback{
		ElectionID: job.ElectionID,
		Content:    job.Content,
		CreatedAt:  truncateTimestamp(time.Now().UTC()),
	}
	return s.DB.WithContext(ctx).Create(&fb).Error
}

func GenerateReceiptCode() (string, error) {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return fmt.Sprintf("BLT-%s", hex.EncodeToString(buffer)), nil
}

// DeriveItemReceiptCode menghasilkan receipt_code unik dan tidak dapat dikorelasikan antar-pertanyaan di tabel ballots.
func DeriveItemReceiptCode(masterReceiptCode, questionID string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s", masterReceiptCode, questionID)))
	return hex.EncodeToString(sum[:])
}

// SignBallotJob menghasilkan HMAC-SHA256 tanpa melibatkan userID
func SignBallotJob(electionID, questionID, candidateID, batchID, receiptCode string) string {
	secret := os.Getenv("BALLOT_SECRET")

	payload := fmt.Sprintf("%s:%s:%s:%s:%s", electionID, questionID, candidateID, batchID, receiptCode)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// SignFeedbackJob menghasilkan HMAC-SHA256 untuk feedback anonim tanpa melibatkan userID
func SignFeedbackJob(electionID, content string) string {
	secret := os.Getenv("BALLOT_SECRET")

	payload := fmt.Sprintf("feedback:%s:%s", electionID, content)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func truncateTimestamp(t time.Time) time.Time {
	return t.UTC().Truncate(timestampBucket)
}

func cryptoShuffle[T any](items []T) {
	for i := len(items) - 1; i > 0; i-- {
		jBig, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			continue
		}
		j := int(jBig.Int64())
		items[i], items[j] = items[j], items[i]
	}
}

func getWorkerJitterBounds() (int, int) {
	minMs := defaultMinJitterMs
	maxMs := defaultMaxJitterMs
	if v, err := strconv.Atoi(os.Getenv("BALLOT_WORKER_MIN_JITTER_MS")); err == nil && v >= 0 {
		minMs = v
	}
	if v, err := strconv.Atoi(os.Getenv("BALLOT_WORKER_MAX_JITTER_MS")); err == nil && v >= minMs {
		maxMs = v
	}
	return minMs, maxMs
}

// getRandomJitter menghasilkan jeda waktu acak dalam milidetik antara minMs dan maxMs
// untuk memutus korelasi waktu antara pencatatan voter log dan persistensi ballot.
func getRandomJitter(minMs, maxMs int) int {
	if maxMs <= minMs {
		return minMs
	}
	span := big.NewInt(int64(maxMs - minMs + 1))
	n, err := rand.Int(rand.Reader, span)
	if err != nil {
		return minMs
	}
	return minMs + int(n.Int64())
}
