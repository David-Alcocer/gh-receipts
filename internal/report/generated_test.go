package report

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/David-Alcocer/gh-receipts/internal/activity"
	"github.com/David-Alcocer/gh-receipts/internal/criteria"
	"github.com/David-Alcocer/gh-receipts/internal/pending"
)

func TestJSONOutputsSayWhenTheyWereGenerated(t *testing.T) {
	tests := []struct {
		name  string
		write func(io.Writer) error
	}{
		{"today", func(w io.Writer) error { return JSON(w, activity.Activity{}, testInfo) }},
		{"next", func(w io.Writer) error { return NextJSON(w, testRepo, pending.Pending{}, testGeneratedAt) }},
		{"criteria", func(w io.Writer) error {
			return CriteriaJSON(w, testRepo, testIssue(criteria.Result{}), testGeneratedAt)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := tt.write(&out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := `  "repository": "o/r",
  "generatedAt": "2026-12-07T16:30:15Z",
`
			if !strings.Contains(out.String(), want) {
				t.Errorf("JSON =\n%s\nwant generatedAt in UTC, in whole seconds, after repository", out.String())
			}
		})
	}
}
