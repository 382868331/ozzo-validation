package validation

import (
	"testing"
	"time"
)

// TestTaskOZZ02 covers the task-bugfix scenario OZZ02:
// DateRule must validate date boundaries and DST dates using the configured
// Location, and a zero-value DateRule (bypassing the Date constructor, hence
// loc == nil) must not panic.
func TestTaskOZZ02(t *testing.T) {
	// 1) Non-UTC Location boundary date (Asia/Kolkata, UTC+5:30):
	// "2022-02-01" parsed in Kolkata is 2022-01-31 18:30 UTC, inside the
	// [2022-01-31 23:00, 2022-02-01 02:00] Kolkata window; parsed as UTC it
	// is outside that window.
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatalf("load Asia/Kolkata: %v", err)
	}
	minTime := time.Date(2022, 1, 31, 23, 0, 0, 0, kolkata)
	maxTime := time.Date(2022, 2, 1, 2, 0, 0, 0, kolkata)

	withLoc := Date("2006-01-02").Min(minTime).Max(maxTime).Location(kolkata)
	if err := withLoc.Validate("2022-02-01"); err != nil {
		t.Fatalf("boundary date in non-UTC Location should be in range, got: %v", err)
	}

	withoutLoc := Date("2006-01-02").Min(minTime).Max(maxTime)
	if err := withoutLoc.Validate("2022-02-01"); err == nil {
		t.Fatalf("expected out-of-range when parsed as UTC, got nil (Location not applied)")
	}

	// 2) DST boundary (America/New_York): 2022-03-13 is the DST switch day.
	// Parsed in New York, "2022-03-13" is 00:00 EDT (UTC-4) and lies inside
	// the [00:00, 23:59:59] New York window; parsed as UTC it would be
	// outside that window.
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("load America/New_York: %v", err)
	}
	dstMin := time.Date(2022, 3, 13, 0, 0, 0, 0, ny)
	dstMax := time.Date(2022, 3, 13, 23, 59, 59, 0, ny)
	dstRule := Date("2006-01-02").Min(dstMin).Max(dstMax).Location(ny)
	if err := dstRule.Validate("2022-03-13"); err != nil {
		t.Fatalf("DST boundary date should be in range with Location, got: %v", err)
	}

	// 3) Zero-value DateRule (bypasses the Date constructor and therefore its
	// default loc: time.UTC) is constructible by external code; Validate must
	// not panic and must accept a valid date.
	var zeroErr error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("zero-value DateRule Validate panicked: %v", r)
			}
		}()
		zeroErr = (DateRule{layout: "2006-01-02"}).Validate("2020-01-01")
	}()
	if zeroErr != nil {
		t.Fatalf("zero-value DateRule Validate should return nil for a valid date, got: %v", zeroErr)
	}
}
