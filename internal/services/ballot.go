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
	"os"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const BallotQueueKey = "ballot:queue"

type BallotJob struct {
	UserID      uint      `json:"user_id"`
	ElectionID  uint      `json:"election_id"`
	CandidateID uint      `json:"candidate_id"`
	BatchID     uint      `json:"batch_id"`
	ReceiptCode string    `json:"receipt_code"`
	Signature   string    `json:"signature"`
	CreatedAt   time.Time `json:"created_at"`
}

type BallotService struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewBallotService(db *gorm.DB, rdb *redis.Client) *BallotService {
	return &BallotService{DB: db, Redis: rdb}
}

func (s *BallotService) PrepareJob(ctx context.Context, userID, electionID, candidateID uint) (BallotJob, error) {
	var user models.User
	if err := s.DB.WithContext(ctx).Preload("Batch").First(&user, userID).Error; err != nil {
		return BallotJob{}, err
	}
	if user.Role == "admin" {
		return BallotJob{}, errors.New("admin tidak dapat melakukan voting")
	}
	if user.IDBatch == nil || *user.IDBatch == 0 {
		return BallotJob{}, errors.New("user belum memiliki batch")
	}

	var election models.Election
	if err := s.DB.WithContext(ctx).First(&election, electionID).Error; err != nil {
		return BallotJob{}, err
	}
	if candidateID == 0 {
		return BallotJob{}, errors.New("candidate tidak valid")
	}

	var candidate models.Candidate
	if err := s.DB.WithContext(ctx).
		Where("id = ? AND id_election = ?", candidateID, electionID).
		First(&candidate).Error; err != nil {
		return BallotJob{}, err
	}

	now := time.Now().UTC()
	if now.Before(election.StartTime.UTC()) {
		return BallotJob{}, errors.New("pemilihan belum dimulai")
	}
	if now.After(election.EndTime.UTC()) {
		return BallotJob{}, errors.New("pemilihan sudah berakhir")
	}

	var existingLog models.VoterLog
	err := s.DB.WithContext(ctx).
		Where("user_id = ? AND election_id = ?", userID, electionID).
		First(&existingLog).Error
	if err == nil {
		return BallotJob{}, errors.New("user sudah melakukan voting pada pemilihan ini")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return BallotJob{}, err
	}

	receiptCode, err := generateReceiptCode()
	if err != nil {
		return BallotJob{}, err
	}

	job := BallotJob{
		UserID:      userID,
		ElectionID:  electionID,
		CandidateID: candidateID,
		BatchID:     *user.IDBatch,
		ReceiptCode: receiptCode,
		Signature:   signBallotJob(userID, electionID, candidateID, *user.IDBatch, receiptCode),
		CreatedAt:   time.Now().UTC(),
	}

	return job, nil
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

		result, err := s.Redis.BLPop(ctx, 5*time.Second, BallotQueueKey).Result()
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			if errors.Is(err, redis.Nil) {
				continue
			}
			log.Printf("ballot worker redis error: %v", err)
			continue
		}
		if len(result) < 2 {
			continue
		}

		var job BallotJob
		if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
			log.Printf("ballot worker invalid payload: %v", err)
			continue
		}

		if err := s.ProcessJob(ctx, job); err != nil {
			log.Printf("ballot worker failed processing receipt %s: %v", job.ReceiptCode, err)
			continue
		}

		log.Printf("ballot persisted successfully for receipt %s", job.ReceiptCode)
	}
}

func (s *BallotService) ProcessJob(ctx context.Context, job BallotJob) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Preload("Batch").First(&user, job.UserID).Error; err != nil {
			return err
		}
		if user.IDBatch == nil || *user.IDBatch == 0 {
			return errors.New("user batch tidak ditemukan")
		}
		if user.Role == "admin" {
			return errors.New("admin tidak dapat melakukan voting")
		}

		var election models.Election
		if err := tx.First(&election, job.ElectionID).Error; err != nil {
			return err
		}
		if time.Now().UTC().Before(election.StartTime.UTC()) || time.Now().UTC().After(election.EndTime.UTC()) {
			return errors.New("pemilihan di luar jadwal")
		}

		var candidate models.Candidate
		if err := tx.Where("id = ? AND id_election = ?", job.CandidateID, job.ElectionID).First(&candidate).Error; err != nil {
			return err
		}

		var existingLog models.VoterLog
		err := tx.Where("user_id = ? AND election_id = ?", job.UserID, job.ElectionID).First(&existingLog).Error
		if err == nil {
			return errors.New("user sudah tercatat voting")
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		ballot := models.Ballot{
			ElectionID:  job.ElectionID,
			CandidateID: job.CandidateID,
			BatchID:     *user.IDBatch,
			ReceiptCode: job.ReceiptCode,
			Signature:   job.Signature,
		}
		if err := tx.Create(&ballot).Error; err != nil {
			return err
		}

		voterLog := models.VoterLog{
			UserID:     job.UserID,
			ElectionID: job.ElectionID,
			VotedAt:    time.Now().UTC(),
		}
		if err := tx.Create(&voterLog).Error; err != nil {
			return err
		}

		return nil
	})
}

func generateReceiptCode() (string, error) {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return fmt.Sprintf("BLT-%s", hex.EncodeToString(buffer)), nil
}

func signBallotJob(userID, electionID, candidateID, batchID uint, receiptCode string) string {
	secret := os.Getenv("BALLOT_SECRET")
	if secret == "" {
		secret = os.Getenv("JWT_SECRET")
	}
	if secret == "" {
		secret = "ballot-secret"
	}

	payload := fmt.Sprintf("%d:%d:%d:%d:%s", userID, electionID, candidateID, batchID, receiptCode)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
