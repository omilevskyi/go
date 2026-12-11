package reporting

import "testing"

func TestStatsSummaryIncludesElapsedTimeBeforeCounters(t *testing.T) {
	stats := Stats{
		DurationMillis: 1234,
		Scanned:        10,
		Modified:       3,
		Skipped:        7,
		Errors:         0,
	}

	got := stats.Summary()
	want := "Elapsed time (ms): 1234\nScanned files: 10\nModified files: 3\nSkipped files: 7\nErrors: 0"
	if got != want {
		t.Fatalf("summary mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}
