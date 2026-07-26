package export

// formatDuration is unexported, so we test it from within the package (white-box).

import (
	"testing"
	"time"
)

func TestFormatDuration_Seconds(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s"},
		{1 * time.Second, "1s"},
		{45 * time.Second, "45s"},
		{59 * time.Second, "59s"},
	}
	for _, tc := range cases {
		got := formatDuration(tc.d)
		if got != tc.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestFormatDuration_Minutes(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{1*time.Minute + 0*time.Second, "1m 0s"},
		{1*time.Minute + 30*time.Second, "1m 30s"},
		{10*time.Minute + 0*time.Second, "10m 0s"},
		{59*time.Minute + 59*time.Second, "59m 59s"},
	}
	for _, tc := range cases {
		got := formatDuration(tc.d)
		if got != tc.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestFormatDuration_Hours(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{1*time.Hour + 0*time.Minute + 0*time.Second, "1h 0m 0s"},
		{1*time.Hour + 30*time.Minute + 15*time.Second, "1h 30m 15s"},
		{2*time.Hour + 5*time.Minute + 3*time.Second, "2h 5m 3s"},
	}
	for _, tc := range cases {
		got := formatDuration(tc.d)
		if got != tc.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestFormatDuration_Rounding(t *testing.T) {
	// 1500ms should round to 2s
	got := formatDuration(1500 * time.Millisecond)
	if got != "2s" {
		t.Errorf("formatDuration(1500ms) = %q, want %q", got, "2s")
	}

	// 499ms should round to 0s
	got = formatDuration(499 * time.Millisecond)
	if got != "0s" {
		t.Errorf("formatDuration(499ms) = %q, want %q", got, "0s")
	}
}
