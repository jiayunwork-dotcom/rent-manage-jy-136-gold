package handlers

import (
	"testing"
	"time"
)

func TestCalculateLateFeeAt_OneDayStillCharges(t *testing.T) {
	due := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)
	got := CalculateLateFeeAt(due, now, 100, 0)
	if got <= 0 {
		t.Fatalf("1 day overdue fee=%v, want > 0", got)
	}
}

func TestCalculateLateFeeAt_AppliesCap(t *testing.T) {
	due := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)
	got := CalculateLateFeeAt(due, now, 100, 0)
	want := 100 * LateFeeCap
	if got != want {
		t.Fatalf("capped fee=%v, want %v", got, want)
	}
}

func TestParseBillDate_InvalidReturnsError(t *testing.T) {
	_, err := ParseBillDate("not-a-date")
	if err == nil {
		t.Fatal("invalid date should return error")
	}
}

func TestProrateByDays_FullMonth(t *testing.T) {
	got := ProrateByDays(3000, 30)
	if got != 3000 {
		t.Fatalf("prorate 30/30 of 3000=%v, want 3000", got)
	}
}

func TestUsageInTier_OnlyThisTier(t *testing.T) {
	got := UsageInTier(20, 10, 30)
	if got != 10 {
		t.Fatalf("usage in tier=%v, want 10", got)
	}
}
