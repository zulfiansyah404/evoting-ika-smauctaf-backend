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
	mrand "math/rand"
	"os"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const BallotQueueKey = "ballot:queue"

// BallotJob merepresentasikan payload suara di Redis tanpa menyertakan identitas voter
type BallotJob struct {
	ElectionID  string `json:"election_id"`
	CandidateID string `json:"candidate_id"`
	BatchID     string `json:"batch_id"`
	ReceiptCode string `json:"receipt_code"`
	Signature   string `json:"signature"`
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
	var user models.User
	if err := s.DB.WithContext(ctx).Preload("Batch").First(&user, "id = ?", userID).Error; err != nil {
		return "", err
	}
	if user.Role == "admin" {
		return "", errors.New("admin tidak dapat melakukan voting")
	}
	if user.IDBatch == nil || strings.TrimSpace(*user.IDBatch) == "" {
		return "", errors.New("user belum memiliki batch")
	}

	var election models.Election
	if err := s.DB.WithContext(ctx).First(&election, "id = ?", electionID).Error; err != nil {
		return "", err
	}
	if strings.TrimSpace(candidateID) == "" {
		return "", errors.New("candidate tidak valid")
	}

	var candidate models.Candidate
	if err := s.DB.WithContext(ctx).
		Where("id = ? AND id_election = ?", candidateID, electionID).
		First(&candidate).Error; err != nil {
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

	receiptCode, err := GenerateReceiptCode()
	if err != nil {
		return "", err
	}

	// Hash receipt code untuk disimpan agar admin tidak bisa melacak
	hash := sha256.Sum256([]byte(receiptCode))
	hashedReceiptCode := hex.EncodeToString(hash[:])

	// Solusi 1: Signature anonim tanpa melibatkan userID
	signature := SignBallotJob(electionID, candidateID, *user.IDBatch, hashedReceiptCode)

	job := BallotJob{
		ElectionID:  electionID,
		CandidateID: candidateID,
		BatchID:     *user.IDBatch,
		ReceiptCode: hashedReceiptCode,
		Signature:   signature,
	}

	// Solusi 3: Catat hak suara voter secara langsung di VoterLog
	voterLog := models.VoterLog{
		UserID:     userID,
		ElectionID: electionID,
		VotedAt:    time.Now().UTC(),
	}

	if err := s.DB.WithContext(ctx).Create(&voterLog).Error; err != nil {
		if strings.Contains(err.Error(), "idx_user_election") || strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			return "", errors.New("user sudah melakukan voting pada pemilihan ini")
		}
		return "", fmt.Errorf("gagal mencatat status pemilih: %w", err)
	}

	// Enqueue anonymous BallotJob ke Redis
	if err := s.Enqueue(ctx, job); err != nil {
		// Rollback pencatatan log voter jika enqueue ke Redis gagal
		_ = s.DB.WithContext(ctx).Where("user_id = ? AND election_id = ?", userID, electionID).Delete(&models.VoterLog{}).Error
		return "", fmt.Errorf("gagal mengirim ballot ke antrean: %w", err)
	}

	// Real-time stat counter (buffered for graphs)
	statsKey := fmt.Sprintf("election:%s:stats", electionID)
	candField := fmt.Sprintf("candidate:%s", candidateID)
	s.Redis.HIncrBy(ctx, statsKey, candField, 1)

	return receiptCode, nil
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
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var jobs []BallotJob
		// Kumpulkan hingga 50 ballot atau tunggu maksimal 10 detik
		for i := 0; i < 50; i++ {
			result, err := s.Redis.BLPop(ctx, 10*time.Second, BallotQueueKey).Result()
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return err
				}
				if errors.Is(err, redis.Nil) {
					break // Timeout tercapai, proses yang sudah terkumpul
				}
				log.Printf("ballot worker redis error: %v", err)
				break
			}
			if len(result) < 2 {
				continue
			}

			var job BallotJob
			if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
				log.Printf("ballot worker invalid payload: %v", err)
				continue
			}
			jobs = append(jobs, job)
		}

		if len(jobs) == 0 {
			continue
		}

		// Acak urutan (Shuffle) seluruh job di batch ini
		mrand.Shuffle(len(jobs), func(i, j int) {
			jobs[i], jobs[j] = jobs[j], jobs[i]
		})

		// Proses job yang sudah diacak dengan jeda waktu acak (timing jitter)
		for _, job := range jobs {
			jitterMs := getRandomJitter(50, 250)
			time.Sleep(time.Duration(jitterMs) * time.Millisecond)

			if err := s.ProcessJob(ctx, job); err != nil {
				log.Printf("ballot worker failed processing receipt %s: %v", job.ReceiptCode, err)
				continue
			}
			log.Printf("ballot persisted successfully for receipt %s", job.ReceiptCode)
		}
	}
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

		// Validasi integritas HMAC signature ballot
		expectedSig := SignBallotJob(job.ElectionID, job.CandidateID, job.BatchID, job.ReceiptCode)
		if job.Signature != expectedSig {
			return errors.New("signature ballot tidak valid")
		}

		ballot := models.Ballot{
			ElectionID:  job.ElectionID,
			CandidateID: job.CandidateID,
			BatchID:     job.BatchID,
			ReceiptCode: job.ReceiptCode,
			Signature:   job.Signature,
		}
		if err := tx.Create(&ballot).Error; err != nil {
			return err
		}

		return nil
	})
}

func GenerateReceiptCode() (string, error) {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return fmt.Sprintf("BLT-%s", hex.EncodeToString(buffer)), nil
}

// SignBallotJob menghasilkan HMAC-SHA256 tanpa melibatkan userID
func SignBallotJob(electionID, candidateID, batchID string, receiptCode string) string {
	secret := os.Getenv("BALLOT_SECRET")

	payload := fmt.Sprintf("%s:%s:%s:%s", electionID, candidateID, batchID, receiptCode)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// getRandomJitter menghasilkan jeda waktu acak dalam milidetik antara minMs dan maxMs
// untuk memutus korelasi waktu antara pencatatan voter log dan persistensi ballot.
func getRandomJitter(minMs, maxMs int) int {
	if maxMs <= minMs {
		return minMs
	}
	b := make([]byte, 1)
	if _, err := rand.Read(b); err != nil {
		return minMs
	}
	return minMs + int(b[0])%(maxMs-minMs+1)
}
