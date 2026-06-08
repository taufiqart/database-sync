package scheduler

import (
	"fmt"
	"testing"
	"time"
)

const (
	intervalConfig = `{"value":30,"unit":"minutes"}`
	cronConfig     = `{"expression":"0 */6 * * *"}`
)

func TestCalculateNextRunInterval(t *testing.T) {
	s := &Scheduler{}
	next, err := s.CalculateNextRun("interval", intervalConfig, "UTC")
	if err != nil {
		t.Fatalf("CalculateNextRun interval failed: %v", err)
	}
	if next == nil {
		t.Fatal("CalculateNextRun interval returned nil")
	}
	expected := time.Now().Add(30 * time.Minute)
	diff := next.Sub(expected)
	if diff < -time.Minute || diff > time.Minute {
		t.Fatalf("CalculateNextRun interval: got %v, expected ~%v (diff %v)", next, expected, diff)
	}
}

func TestCalculateNextRunCron(t *testing.T) {
	s := &Scheduler{}
	next, err := s.CalculateNextRun("cron", cronConfig, "UTC")
	if err != nil {
		t.Fatalf("CalculateNextRun cron failed: %v", err)
	}
	if next == nil {
		t.Fatal("CalculateNextRun cron returned nil")
	}
	if !next.After(time.Now()) {
		t.Fatal("CalculateNextRun cron should be in the future")
	}
	// 0 */6 * * * fires at minute 0 every 6 hours
	if next.Minute() != 0 {
		t.Fatalf("CalculateNextRun cron: expected minute 0, got %d", next.Minute())
	}
	if next.Hour()%6 != 0 {
		t.Fatalf("CalculateNextRun cron: expected hour multiple of 6, got %d", next.Hour())
	}
}

func TestCalculateNextRunOneTimeFuture(t *testing.T) {
	s := &Scheduler{}
	future := time.Now().Add(2 * time.Hour).Format(time.RFC3339)
	cfg := fmt.Sprintf(`{"run_at":"%s"}`, future)
	next, err := s.CalculateNextRun("one_time", cfg, "UTC")
	if err != nil {
		t.Fatalf("CalculateNextRun one_time future failed: %v", err)
	}
	if next == nil {
		t.Fatal("CalculateNextRun one_time future returned nil")
	}
}

func TestCalculateNextRunOneTimePast(t *testing.T) {
	s := &Scheduler{}
	past := time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	cfg := fmt.Sprintf(`{"run_at":"%s"}`, past)
	next, err := s.CalculateNextRun("one_time", cfg, "UTC")
	if err != nil {
		t.Fatalf("CalculateNextRun one_time past failed: %v", err)
	}
	if next != nil {
		t.Fatal("CalculateNextRun one_time past should return nil")
	}
}

func TestCalculateNextRunInvalidType(t *testing.T) {
	s := &Scheduler{}
	_, err := s.CalculateNextRun("unknown", "{}", "UTC")
	if err == nil {
		t.Fatal("CalculateNextRun unknown type should fail")
	}
}

func TestCalculateNextRunInvalidJSON(t *testing.T) {
	s := &Scheduler{}
	_, err := s.CalculateNextRun("interval", "{invalid", "UTC")
	if err == nil {
		t.Fatal("CalculateNextRun invalid JSON should fail")
	}
}

func TestCalculateNextRunInvalidCronExpr(t *testing.T) {
	s := &Scheduler{}
	_, err := s.CalculateNextRun("cron", `{"expression":"bad-cron"}`, "UTC")
	if err == nil {
		t.Fatal("CalculateNextRun bad cron expression should fail")
	}
}

func TestCalculateNextRunTimezone(t *testing.T) {
	s := &Scheduler{}
	next, err := s.CalculateNextRun("interval", intervalConfig, "Asia/Jakarta")
	if err != nil {
		t.Fatalf("CalculateNextRun with timezone failed: %v", err)
	}
	if next == nil {
		t.Fatal("CalculateNextRun with timezone returned nil")
	}
}

func TestGetNextNRunsInterval(t *testing.T) {
	s := &Scheduler{}
	runs, err := s.GetNextNRuns("interval", `{"value":10,"unit":"minutes"}`, "UTC", 5)
	if err != nil {
		t.Fatalf("GetNextNRuns interval failed: %v", err)
	}
	if len(runs) != 5 {
		t.Fatalf("GetNextNRuns interval: got %d runs, want 5", len(runs))
	}
	for i := 1; i < len(runs); i++ {
		diff := runs[i].Sub(runs[i-1])
		if diff != 10*time.Minute {
			t.Fatalf("GetNextNRuns interval gap %d: got %v, want 10m", i, diff)
		}
	}
}

func TestGetNextNRunsIntervalHours(t *testing.T) {
	s := &Scheduler{}
	runs, err := s.GetNextNRuns("interval", `{"value":2,"unit":"hours"}`, "UTC", 3)
	if err != nil {
		t.Fatalf("GetNextNRuns interval hours failed: %v", err)
	}
	if len(runs) != 3 {
		t.Fatalf("GetNextNRuns interval hours: got %d runs, want 3", len(runs))
	}
}

func TestGetNextNRunsIntervalDays(t *testing.T) {
	s := &Scheduler{}
	runs, err := s.GetNextNRuns("interval", `{"value":1,"unit":"days"}`, "UTC", 2)
	if err != nil {
		t.Fatalf("GetNextNRuns interval days failed: %v", err)
	}
	if len(runs) != 2 {
		t.Fatalf("GetNextNRuns interval days: got %d runs, want 2", len(runs))
	}
}

func TestGetNextNRunsCron(t *testing.T) {
	s := &Scheduler{}
	runs, err := s.GetNextNRuns("cron", `{"expression":"0 0 * * *"}`, "UTC", 3)
	if err != nil {
		t.Fatalf("GetNextNRuns cron failed: %v", err)
	}
	if len(runs) != 3 {
		t.Fatalf("GetNextNRuns cron: got %d runs, want 3", len(runs))
	}
	// Each run should be ~24h apart
	for i := 1; i < len(runs); i++ {
		diff := runs[i].Sub(runs[i-1])
		if diff.Hours() < 23 || diff.Hours() > 25 {
			t.Fatalf("GetNextNRuns cron gap %d: got %v, want ~24h", i, diff)
		}
	}
}

func TestGetNextNRunsOneTimeFuture(t *testing.T) {
	s := &Scheduler{}
	future := time.Now().Add(1 * time.Hour).Format(time.RFC3339)
	cfg := fmt.Sprintf(`{"run_at":"%s"}`, future)
	runs, err := s.GetNextNRuns("one_time", cfg, "UTC", 5)
	if err != nil {
		t.Fatalf("GetNextNRuns one_time future failed: %v", err)
	}
	if len(runs) != 1 {
		t.Fatalf("GetNextNRuns one_time: got %d runs, want 1", len(runs))
	}
}

func TestGetNextNRunsOneTimePast(t *testing.T) {
	s := &Scheduler{}
	past := time.Now().Add(-1 * time.Hour).Format(time.RFC3339)
	cfg := fmt.Sprintf(`{"run_at":"%s"}`, past)
	runs, err := s.GetNextNRuns("one_time", cfg, "UTC", 5)
	if err != nil {
		t.Fatalf("GetNextNRuns one_time past failed: %v", err)
	}
	if len(runs) != 0 {
		t.Fatalf("GetNextNRuns one_time past: got %d runs, want 0", len(runs))
	}
}

func TestGetNextNRunsInvalidType(t *testing.T) {
	s := &Scheduler{}
	_, err := s.GetNextNRuns("unknown", "{}", "UTC", 5)
	if err == nil {
		t.Fatal("GetNextNRuns unknown type should fail")
	}
}

func TestIntervalToDuration(t *testing.T) {
	tests := []struct {
		value int
		unit  string
		want  time.Duration
	}{
		{30, "minutes", 30 * time.Minute},
		{2, "hours", 2 * time.Hour},
		{1, "days", 24 * time.Hour},
		{15, "unknown", 15 * time.Minute},
	}
	for _, tt := range tests {
		got := intervalToDuration(tt.value, tt.unit)
		if got != tt.want {
			t.Errorf("intervalToDuration(%d, %q) = %v, want %v", tt.value, tt.unit, got, tt.want)
		}
	}
}

func TestIntervalToEvery(t *testing.T) {
	tests := []struct {
		value int
		unit  string
		want  string
	}{
		{30, "minutes", "@every 30m"},
		{2, "hours", "@every 2h"},
		{1, "days", "@every 24h"},
		{15, "unknown", "@every 15m"},
	}
	for _, tt := range tests {
		got := intervalToEvery(tt.value, tt.unit)
		if got != tt.want {
			t.Errorf("intervalToEvery(%d, %q) = %q, want %q", tt.value, tt.unit, got, tt.want)
		}
	}
}
