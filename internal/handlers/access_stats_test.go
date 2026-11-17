package handlers

import (
	"context"
	"testing"

	"evoting-ika-smauctaf-backend/internal/models"
)

func TestIsPublicElectionStatus(t *testing.T) {
	tests := []struct {
		status string
		want   bool
	}{
		{models.ElectionStatusActive, true},
		{models.ElectionStatusComplete, true},
		{models.ElectionStatusInactive, false},
		{"draft", false},
		{"", false},
	}

	for _, tc := range tests {
		if got := isPublicElectionStatus(tc.status); got != tc.want {
			t.Errorf("isPublicElectionStatus(%q) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestRedisStatsKeyHelpers(t *testing.T) {
	if got := electionStatsKey("e-123"); got != "election:e-123:stats" {
		t.Errorf("electionStatsKey() = %q, want %q", got, "election:e-123:stats")
	}
	if got := candidateStatsField("c-456"); got != "candidate:c-456" {
		t.Errorf("candidateStatsField() = %q, want %q", got, "candidate:c-456")
	}

	// Nil Redis client should be a safe no-op
	clearElectionStatsCache(context.Background(), nil, "e-123", "e-456")
	removeCandidateStatsFields(context.Background(), nil, "e-123", "c-456")
}
