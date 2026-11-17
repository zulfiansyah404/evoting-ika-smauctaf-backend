package services

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
)

func TestGenerateReceiptCode(t *testing.T) {
	receipt1, err := GenerateReceiptCode()
	if err != nil {
		t.Fatalf("GenerateReceiptCode error: %v", err)
	}

	if !strings.HasPrefix(receipt1, "BLT-") {
		t.Errorf("Expected prefix BLT-, got %s", receipt1)
	}

	// BLT- (4 chars) + 8 bytes hex (16 chars) = 20 chars
	if len(receipt1) != 20 {
		t.Errorf("Expected length 20, got %d for %s", len(receipt1), receipt1)
	}

	receipt2, err := GenerateReceiptCode()
	if err != nil {
		t.Fatalf("GenerateReceiptCode error: %v", err)
	}

	if receipt1 == receipt2 {
		t.Errorf("Expected unique receipt codes, but got identical: %s and %s", receipt1, receipt2)
	}
}

func TestDeriveItemReceiptCode_UniquePerQuestion(t *testing.T) {
	master := "BLT-0123456789abcdef"
	r1 := DeriveItemReceiptCode(master, "q-1")
	r2 := DeriveItemReceiptCode(master, "q-2")
	r1Again := DeriveItemReceiptCode(master, "q-1")

	if len(r1) != 64 || len(r2) != 64 {
		t.Fatalf("Expected 64-char SHA-256 hex, got %d and %d", len(r1), len(r2))
	}
	if r1 == r2 {
		t.Errorf("Expected distinct derived receipt codes for different questions, got %s", r1)
	}
	if r1 != r1Again {
		t.Errorf("Expected deterministic derived receipt code, got %s vs %s", r1, r1Again)
	}
}

func TestSignBallotJob_AnonymityAndIntegrity(t *testing.T) {
	os.Setenv("BALLOT_SECRET", "test_ballot_secret_key_32_characters_long!")

	electionID := "e1111111-1111-1111-1111-111111111111"
	questionID := "q1111111-1111-1111-1111-111111111111"
	candidateID := "c2222222-2222-2222-2222-222222222222"
	batchID := "b3333333-3333-3333-3333-333333333333"
	receiptCode := "BLT-0123456789abcdef"

	sig1 := SignBallotJob(electionID, questionID, candidateID, batchID, receiptCode)
	if len(sig1) != 64 {
		t.Errorf("Expected 64-char HMAC-SHA256 hex string, got len %d (%s)", len(sig1), sig1)
	}

	// Deterministic with same parameters
	sig2 := SignBallotJob(electionID, questionID, candidateID, batchID, receiptCode)
	if sig1 != sig2 {
		t.Errorf("Expected deterministic signature, got %s vs %s", sig1, sig2)
	}

	// Different question -> different signature
	sigDifferentQuestion := SignBallotJob(electionID, "q2222222-2222-2222-2222-222222222222", candidateID, batchID, receiptCode)
	if sig1 == sigDifferentQuestion {
		t.Errorf("Expected different signature for different question")
	}

	// Different candidate -> different signature
	sigDifferentCandidate := SignBallotJob(electionID, questionID, "c3333333-3333-3333-3333-333333333333", batchID, receiptCode)
	if sig1 == sigDifferentCandidate {
		t.Errorf("Expected different signature for different candidate")
	}

	// Different receipt -> different signature
	sigDifferentReceipt := SignBallotJob(electionID, questionID, candidateID, batchID, "BLT-fedcba9876543210")
	if sig1 == sigDifferentReceipt {
		t.Errorf("Expected different signature for different receipt code")
	}
}

func TestSignFeedbackJob(t *testing.T) {
	os.Setenv("BALLOT_SECRET", "test_ballot_secret_key_32_characters_long!")

	sig1 := SignFeedbackJob("e1", "Bagus sekali")
	sig2 := SignFeedbackJob("e1", "Bagus sekali")
	sigDiff := SignFeedbackJob("e1", "Perlu perbaikan")

	if len(sig1) != 64 {
		t.Fatalf("Expected 64-char signature, got %d", len(sig1))
	}
	if sig1 != sig2 {
		t.Errorf("Expected deterministic feedback signature")
	}
	if sig1 == sigDiff {
		t.Errorf("Expected different signature for different content")
	}
}

func TestNormalizeAndValidateVotes(t *testing.T) {
	q1 := "q1"
	q2 := "q2"
	questions := []models.Question{
		{ID: q1, Title: "Ketua", IsRequired: true},
		{ID: q2, Title: "Sekretaris", IsRequired: false},
	}
	candidates := map[string]*models.Candidate{
		"c1": {ID: "c1", IDQuestion: &q1},
		"c2": {ID: "c2", IDQuestion: &q1},
		"c3": {ID: "c3", IDQuestion: &q2},
	}
	lookup := func(id string) (*models.Candidate, error) {
		c, ok := candidates[id]
		if !ok {
			return nil, fmt.Errorf("not found: %s", id)
		}
		return c, nil
	}

	t.Run("valid multi-question votes with inferred and explicit QuestionID", func(t *testing.T) {
		got, err := normalizeAndValidateVotes([]VoteItem{
			{CandidateID: "c1"},
			{QuestionID: q2, CandidateID: "c3"},
		}, questions, lookup)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 2 || got[0].QuestionID != q1 || got[1].QuestionID != q2 {
			t.Fatalf("unexpected normalized votes: %+v", got)
		}
	})

	t.Run("rejects duplicate QuestionID", func(t *testing.T) {
		_, err := normalizeAndValidateVotes([]VoteItem{
			{QuestionID: q1, CandidateID: "c1"},
			{QuestionID: q1, CandidateID: "c2"},
		}, questions, lookup)
		if err == nil || !strings.Contains(err.Error(), "duplikasi") {
			t.Fatalf("expected duplicate error, got: %v", err)
		}
	})

	t.Run("rejects duplicate QuestionID when inferred from candidate", func(t *testing.T) {
		_, err := normalizeAndValidateVotes([]VoteItem{
			{CandidateID: "c1"},
			{CandidateID: "c2"},
		}, questions, lookup)
		if err == nil || !strings.Contains(err.Error(), "duplikasi") {
			t.Fatalf("expected duplicate error, got: %v", err)
		}
	})

	t.Run("rejects candidate from different question", func(t *testing.T) {
		_, err := normalizeAndValidateVotes([]VoteItem{
			{QuestionID: q1, CandidateID: "c3"},
		}, questions, lookup)
		if err == nil || !strings.Contains(err.Error(), "tidak termasuk") {
			t.Fatalf("expected mismatch error, got: %v", err)
		}
	})

	t.Run("rejects missing required question", func(t *testing.T) {
		_, err := normalizeAndValidateVotes([]VoteItem{
			{QuestionID: q2, CandidateID: "c3"},
		}, questions, lookup)
		if err == nil || !strings.Contains(err.Error(), "wajib dijawab") {
			t.Fatalf("expected required question error, got: %v", err)
		}
	})
}

func TestTruncateTimestamp(t *testing.T) {
	ts := time.Date(2026, 11, 17, 10, 14, 37, 123456, time.UTC)
	got := truncateTimestamp(ts)
	want := time.Date(2026, 11, 17, 10, 10, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("truncateTimestamp(%v) = %v, want %v", ts, got, want)
	}
}

func TestGetRandomJitter(t *testing.T) {
	min := 500
	max := 3000

	for i := 0; i < 50; i++ {
		jitter := getRandomJitter(min, max)
		if jitter < min || jitter > max {
			t.Errorf("Jitter %d out of bounds [%d, %d]", jitter, min, max)
		}
	}
}

func TestCryptoShuffle_PreservesElements(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8}
	cryptoShuffle(items)
	seen := make(map[int]bool)
	for _, v := range items {
		seen[v] = true
	}
	if len(seen) != 8 {
		t.Errorf("Expected 8 unique elements after shuffle, got %d (%v)", len(seen), items)
	}
}
