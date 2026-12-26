package calendar

import (
	"testing"
	"time"
)

func TestBuildEventDateTimes(t *testing.T) {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	t.Run("timed event uses configured timezone", func(t *testing.T) {
		start, end, err := buildEventDateTimes("2026-12-26", "18:00", loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if start.DateTime != "2026-12-26T18:00:00-03:00" {
			t.Fatalf("start.DateTime = %q, want 2026-12-26T18:00:00-03:00", start.DateTime)
		}
		if end.DateTime != "2026-12-26T19:00:00-03:00" {
			t.Fatalf("end.DateTime = %q, want 2026-12-26T19:00:00-03:00", end.DateTime)
		}
		if start.TimeZone != "America/Argentina/Buenos_Aires" {
			t.Fatalf("start.TimeZone = %q, want America/Argentina/Buenos_Aires", start.TimeZone)
		}
	})

	t.Run("all-day event omits datetime", func(t *testing.T) {
		start, end, err := buildEventDateTimes("2026-12-26", "", loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if start.Date != "2026-12-26" || end.Date != "2026-12-26" {
			t.Fatalf("unexpected dates: start=%q end=%q", start.Date, end.Date)
		}
		if start.DateTime != "" || end.DateTime != "" {
			t.Fatalf("expected empty DateTime for all-day event")
		}
	})
}
