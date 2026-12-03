package domain

import (
	"sort"
	"strings"
	"testing"
)

// laravelGoDocs maps every page of the Laravel for Go 0.x docs
// (https://laravel.com/go/docs/0.x, 67 pages, read 2026-12-03) to the Go pack
// competency that covers it. A docs page added or removed upstream changes
// this table when the pack is re-verified (verifiedAgainst.laravelGoVersion).
var laravelGoDocs = map[string]string{
	"installation": "go.laravel.app-structure",
	"development":  "go.laravel.app-structure",
	"structure":    "go.laravel.app-structure",

	"configuration": "go.laravel.context-lifecycle",
	"lifecycle":     "go.laravel.context-lifecycle",
	"context":       "go.laravel.context-lifecycle",

	"services": "go.laravel.services",

	"routing":    "go.laravel.routing-handlers",
	"handlers":   "go.laravel.routing-handlers",
	"middleware": "go.laravel.routing-handlers",

	"requests":   "go.laravel.requests-validation",
	"validation": "go.laravel.requests-validation",
	"responses":  "go.laravel.requests-validation",
	"urls":       "go.laravel.requests-validation",

	"session": "go.laravel.web-state",
	"cookies": "go.laravel.web-state",
	"csrf":    "go.laravel.web-state",

	"errors":  "go.laravel.errors-observability",
	"logging": "go.laravel.errors-observability",
	"tracing": "go.laravel.errors-observability",

	"database":   "go.laravel.migrations-schema",
	"schema":     "go.laravel.migrations-schema",
	"migrations": "go.laravel.migrations-schema",
	"seeding":    "go.laravel.migrations-schema",

	"queries":    "go.laravel.queries-transactions",
	"pagination": "go.laravel.queries-transactions",

	"models":    "go.laravel.models",
	"factories": "go.laravel.models",

	"model-relationships": "go.laravel.relationships-search",
	"search":              "go.laravel.relationships-search",

	"inertia": "go.laravel.inertia-frontend",
	"vite":    "go.laravel.inertia-frontend",
	"head":    "go.laravel.inertia-frontend",

	"views":     "go.laravel.views-templates",
	"templates": "go.laravel.views-templates",

	"authentication": "go.laravel.authentication",
	"passwords":      "go.laravel.authentication",
	"verification":   "go.laravel.authentication",

	"authorization": "go.laravel.authorization",

	"encryption": "go.laravel.encryption-hashing",
	"hashing":    "go.laravel.encryption-hashing",

	"social-login": "go.laravel.social-login",

	"queues": "go.laravel.queues-events",
	"events": "go.laravel.queues-events",

	"workflows": "go.laravel.workflows",

	"scheduling": "go.laravel.scheduling-console",
	"console":    "go.laravel.scheduling-console",
	"tasks":      "go.laravel.scheduling-console",
	"processes":  "go.laravel.scheduling-console",

	"cache":         "go.laravel.cache-redis",
	"redis":         "go.laravel.cache-redis",
	"rate-limiting": "go.laravel.cache-redis",
	"feature-flags": "go.laravel.cache-redis",

	"filesystem":  "go.laravel.storage-http-client",
	"http-client": "go.laravel.storage-http-client",

	"mail":          "go.laravel.notifications",
	"notifications": "go.laravel.notifications",
	"slack":         "go.laravel.notifications",
	"sms":           "go.laravel.notifications",

	"time":    "go.laravel.support-helpers",
	"lottery": "go.laravel.support-helpers",
	"strings": "go.laravel.support-helpers",

	"broadcasting": "go.laravel.realtime",
	"websockets":   "go.laravel.realtime",

	"testing": "go.laravel.testing",

	"packages": "go.laravel.packages",

	"deployment": "go.laravel.deployment",
}

// notFromADocsPage are Laravel competencies about applying the framework
// rather than one docs page.
var notFromADocsPage = map[string]bool{"go.laravel.porting": true}

func TestGoPackCoversEveryLaravelForGoDocsPage(t *testing.T) {
	pack, err := NewRegistry().Load("go")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(laravelGoDocs); got != 67 {
		t.Errorf("docs pages = %d, want the 67 pages of the 0.x docs", got)
	}
	if pack.VerifiedAgainst["laravelGoVersion"] == "" || pack.VerifiedAgainst["laravelGoDocs"] == "" {
		t.Errorf("verifiedAgainst lacks the Laravel for Go version and docs: %v", pack.VerifiedAgainst)
	}

	covered := map[string]bool{}
	for page, id := range laravelGoDocs {
		if !pack.HasCompetency(id) {
			t.Errorf("docs page %q maps to %q, which the Go pack does not define", page, id)
		}
		covered[id] = true
	}
	var uncovered []string
	for _, competency := range pack.Competencies {
		if strings.HasPrefix(competency.ID, "go.laravel.") && !covered[competency.ID] && !notFromADocsPage[competency.ID] {
			uncovered = append(uncovered, competency.ID)
		}
	}
	sort.Strings(uncovered)
	if len(uncovered) != 0 {
		t.Errorf("Laravel competencies no docs page maps to: %v", uncovered)
	}
}

// Laravel for Go is taught on top of the stdlib: every Laravel competency
// reaches go.runtime.context, and none is a root of the prerequisite graph.
func TestLaravelCompetenciesBuildOnTheGoFoundations(t *testing.T) {
	pack, err := NewRegistry().Load("go")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Competency{}
	for _, competency := range pack.Competencies {
		byID[competency.ID] = competency
	}
	var reaches func(id, target string, seen map[string]bool) bool
	reaches = func(id, target string, seen map[string]bool) bool {
		for _, prerequisite := range byID[id].Prerequisites {
			if prerequisite == target {
				return true
			}
			if !seen[prerequisite] {
				seen[prerequisite] = true
				if reaches(prerequisite, target, seen) {
					return true
				}
			}
		}
		return false
	}
	for id := range byID {
		if !strings.HasPrefix(id, "go.laravel.") || id == "go.laravel.app-structure" {
			continue
		}
		if !reaches(id, "go.runtime.context", map[string]bool{}) {
			t.Errorf("%s does not build on go.runtime.context", id)
		}
	}
	if !reaches("go.laravel.app-structure", "go.language.packages-modules", map[string]bool{}) {
		t.Error("go.laravel.app-structure does not build on go.language.packages-modules")
	}
}
