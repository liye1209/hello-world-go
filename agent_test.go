package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestAnalyzeIncidentUsesExplicitSeverity(t *testing.T) {
	result := AnalyzeIncident(Incident{
		Service:  "checkout",
		Owner:    "payments",
		Severity: "critical",
		Summary:  "checkout failures",
		Runbook:  "https://example.com/runbooks/checkout",
	})

	if result.Priority != "P1" {
		t.Fatalf("expected P1, got %s", result.Priority)
	}
	if !result.Escalate {
		t.Fatal("expected P1 incident to escalate")
	}
	if result.Confidence != "high" {
		t.Fatalf("expected high confidence, got %s", result.Confidence)
	}
	if len(result.Actions) == 0 {
		t.Fatal("expected recommended actions")
	}
}

func TestAnalyzeIncidentInfersPriorityFromSignals(t *testing.T) {
	result := AnalyzeIncident(Incident{
		Service: "api",
		Summary: "latency spike",
		Signals: []string{
			"p95 latency above SLO",
			"5xx rate elevated",
		},
	})

	if result.Priority != "P2" {
		t.Fatalf("expected P2, got %s", result.Priority)
	}
	if result.Owner != "unassigned" {
		t.Fatalf("expected default owner, got %s", result.Owner)
	}
	if len(result.Assumptions) != 2 {
		t.Fatalf("expected two assumptions, got %d", len(result.Assumptions))
	}
}

func TestRunPrintsJSON(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{
		"--service", "search",
		"--owner", "platform",
		"--severity", "low",
		"--summary", "single replica warning",
		"--json",
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"priority": "P4"`) {
		t.Fatalf("expected JSON priority P4, got %s", stdout.String())
	}
}
