package services

import (
	"os"
	"strings"
	"testing"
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

func TestSignBallotJob_AnonymityAndIntegrity(t *testing.T) {
	os.Setenv("BALLOT_SECRET", "test_secret_key_123")

	electionID := "e1111111-1111-1111-1111-111111111111"
	candidateID := "c2222222-2222-2222-2222-222222222222"
	batchID := "b3333333-3333-3333-3333-333333333333"
	receiptCode := "BLT-0123456789abcdef"

	sig1 := SignBallotJob(electionID, candidateID, batchID, receiptCode)
	if len(sig1) != 64 {
		t.Errorf("Expected 64-char HMAC-SHA256 hex string, got len %d (%s)", len(sig1), sig1)
	}

	// Deterministic with same parameters
	sig2 := SignBallotJob(electionID, candidateID, batchID, receiptCode)
	if sig1 != sig2 {
		t.Errorf("Expected deterministic signature, got %s vs %s", sig1, sig2)
	}

	// Different candidate -> different signature
	sigDifferentCandidate := SignBallotJob(electionID, "c3333333-3333-3333-3333-333333333333", batchID, receiptCode)
	if sig1 == sigDifferentCandidate {
		t.Errorf("Expected different signature for different candidate")
	}

	// Different receipt -> different signature
	sigDifferentReceipt := SignBallotJob(electionID, candidateID, batchID, "BLT-fedcba9876543210")
	if sig1 == sigDifferentReceipt {
		t.Errorf("Expected different signature for different receipt code")
	}
}

func TestGetRandomJitter(t *testing.T) {
	min := 50
	max := 250

	for i := 0; i < 50; i++ {
		jitter := getRandomJitter(min, max)
		if jitter < min || jitter > max {
			t.Errorf("Jitter %d out of bounds [%d, %d]", jitter, min, max)
		}
	}
}
