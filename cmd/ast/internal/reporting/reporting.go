// Package reporting defines processing statistics and aggregated errors.
package reporting

import (
	"fmt"
	"strings"
)

// Stats stores run-level processing counters.
type Stats struct {
	DurationMillis int64
	Scanned        int
	Modified       int
	Skipped        int
	Errors         int
}

// Summary renders a human-readable report.
func (s Stats) Summary() string {
	return fmt.Sprintf(
		"Elapsed time (ms): %d\nScanned files: %d\nModified files: %d\nSkipped files: %d\nErrors: %d",
		s.DurationMillis,
		s.Scanned,
		s.Modified,
		s.Skipped,
		s.Errors,
	)
}

// ErrorList aggregates non-fatal per-file errors.
type ErrorList struct {
	errs []error
}

// Append adds one processing error.
func (l *ErrorList) Append(err error) {
	if err == nil {
		return
	}
	l.errs = append(l.errs, err)
}

// Len returns the number of aggregated errors.
func (l *ErrorList) Len() int {
	return len(l.errs)
}

// Errors returns a copy of the aggregated errors.
func (l *ErrorList) Errors() []error {
	out := make([]error, len(l.errs))
	copy(out, l.errs)
	return out
}

// Error returns a compact aggregate error string.
func (l *ErrorList) Error() string {
	if len(l.errs) == 1 {
		return l.errs[0].Error()
	}
	return fmt.Sprintf("%d errors occurred", len(l.errs))
}

// DetailedError formats each error on its own line.
func (l *ErrorList) DetailedError() string {
	if len(l.errs) == 0 {
		return ""
	}
	lines := make([]string, 0, len(l.errs))
	for _, err := range l.errs {
		lines = append(lines, err.Error())
	}
	return strings.Join(lines, "\n")
}
