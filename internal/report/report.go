// Package report renders activity as text for people and JSON for agents. It
// never fetches data, so other interfaces can reuse the same activity.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/cli/go-gh/v2/pkg/repository"

	"github.com/David-Alcocer/gh-receipts/internal/activity"
	"github.com/David-Alcocer/gh-receipts/internal/project"
)

// schemaVersion changes when the JSON output changes in an incompatible way.
// docs/today-json.md documents the schema.
const schemaVersion = 1

// Info describes the report around the activity.
type Info struct {
	Repo  repository.Repository
	Since time.Time
	// SinceSource explains where Since came from, such as "last session".
	SinceSource string
	// Project is nil when no project is selected.
	Project *project.Project
	// GeneratedAt is when the run started. Only the JSON shows it.
	GeneratedAt time.Time
}

// document is the JSON output.
type document struct {
	SchemaVersion  int                    `json:"schemaVersion"`
	Repository     string                 `json:"repository"`
	GeneratedAt    time.Time              `json:"generatedAt"`
	Since          time.Time              `json:"since"`
	Viewer         string                 `json:"viewer"`
	DefaultBranch  string                 `json:"defaultBranch"`
	MergedPRs      []activity.PullRequest `json:"mergedPRs"`
	OpenedPRs      []activity.PullRequest `json:"openedPRs"`
	ReviewRequests []activity.PullRequest `json:"reviewRequests"`
	Reviews        []activity.Review      `json:"reviews"`
	Comments       []activity.Comment     `json:"comments"`
	Issues         []activity.Issue       `json:"issues"`
	IssueEvents    []activity.IssueEvent  `json:"issueEvents"`
	FailedChecks   []activity.FailedCheck `json:"failedChecks"`
	Project        *project.Project       `json:"project"`
	Warnings       []string               `json:"warnings"`
}

// JSON writes the complete activity. Unlike Text, it never limits sections.
func JSON(w io.Writer, a activity.Activity, info Info) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(document{
		SchemaVersion:  schemaVersion,
		Repository:     info.Repo.Owner + "/" + info.Repo.Name,
		GeneratedAt:    generatedTime(info.GeneratedAt),
		Since:          info.Since,
		Viewer:         a.Viewer,
		DefaultBranch:  a.DefaultBranch,
		MergedPRs:      nonNil(a.MergedPRs),
		OpenedPRs:      nonNil(a.OpenedPRs),
		ReviewRequests: nonNil(a.ReviewRequests),
		Reviews:        nonNil(a.Reviews),
		Comments:       nonNil(a.Comments),
		Issues:         nonNil(a.Issues),
		IssueEvents:    nonNil(a.IssueEvents),
		FailedChecks:   nonNil(a.FailedChecks),
		Project:        info.Project,
		Warnings:       nonNil(a.Warnings),
	})
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

// nonNil makes an empty list encode as [] instead of null.
func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

// generatedTime is how every JSON output writes when it was generated: in UTC
// and in whole seconds, which jq's fromdateiso8601 requires.
func generatedTime(at time.Time) time.Time {
	return at.UTC().Truncate(time.Second)
}
