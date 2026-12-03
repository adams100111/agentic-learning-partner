package learning

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/adams100111/agentic-learning-partner/internal/domain"
	"github.com/adams100111/agentic-learning-partner/internal/workspace"
)

func TestPlanDoesNotDowngradeStrongButStaleCompetency(t *testing.T) {
	root := t.TempDir()
	writeLearning(t, root, "state/competencies.yaml", `schemaVersion: 1
competencies:
  - id: go.runtime.context
    domain: go
    level: strong
    confidence: high
    assessmentId: asmt_context
    lastVerified: 2025-01-01T00:00:00Z
`)
	validator, err := workspace.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	queue, plan, err := (GoPlanner{Root: root, Validator: validator, Registry: domain.NewRegistry()}).Build(
		time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC), 100,
	)
	if err != nil {
		t.Fatal(err)
	}
	foundReview := false
	for _, item := range queue.Items {
		if item.Competency == "go.runtime.context" {
			foundReview = true
		}
	}
	if !foundReview {
		t.Fatal("stale strong context competency should be due for review")
	}
	for _, item := range plan.Items {
		if item.Competency == "go.runtime.context" && item.Mode == "full" {
			t.Fatal("stale strong competency must not be downgraded to full reteaching")
		}
	}
}

func TestDiagnosticSkipsActivitiesWhoseCompetenciesAreStrong(t *testing.T) {
	root := t.TempDir()
	writeLearning(t, root, "state/competencies.yaml", `schemaVersion: 1
competencies:
  - id: go.language.slices
    domain: go
    level: strong
    confidence: high
    assessmentId: asmt_slices
    lastVerified: 2026-10-01T00:00:00Z
`)
	diagnostic, err := (GoPlanner{Root: root, Registry: domain.NewRegistry()}).Diagnostic(100)
	if err != nil {
		t.Fatal(err)
	}
	for _, activity := range diagnostic.Activities {
		if activity.ID == "go-diag-slice-aliasing" {
			t.Fatal("slice activity should be skipped when its only competency is strong")
		}
	}
}

func writeLearning(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A learner with no assessments has every competency at the same priority.
// The plan then follows the pack: prerequisite depth, then pack area, so the
// first items are language foundations, not the framework or elective areas
// that sort first by ID.
func TestPlanOrdersEqualPriorityByPrerequisiteDepthThenPackArea(t *testing.T) {
	root := t.TempDir()
	validator, err := workspace.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	registry := domain.NewRegistry()
	queue, plan, err := (GoPlanner{Root: root, Validator: validator, Registry: registry}).Build(
		time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), 10,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 10 || plan.Items[0].Competency != "go.language.syntax" {
		t.Fatalf("plan = %+v, want 10 items starting with go.language.syntax", plan.Items)
	}
	pack, err := registry.Load("go")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range plan.Items {
		if area := domain.AreaOf(item.Competency); area == "laravel" || area == "clients" {
			t.Errorf("%s is in the first ten for a learner with no evidence: %+v", item.Competency, plan.Items)
		}
	}
	// Equal priorities never place a competency before one of its prerequisites.
	placed := map[string]bool{}
	for _, item := range queue.Items {
		for _, competency := range pack.Competencies {
			if competency.ID != item.Competency {
				continue
			}
			for _, prerequisite := range competency.Prerequisites {
				if !placed[prerequisite] {
					t.Errorf("review queue lists %s before its prerequisite %s", item.Competency, prerequisite)
				}
			}
		}
		placed[item.Competency] = true
	}
}
