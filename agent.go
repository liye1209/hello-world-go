package main

import (
	"fmt"
	"strings"
)

type Incident struct {
	Service  string   `json:"service"`
	Owner    string   `json:"owner"`
	Severity string   `json:"severity_hint,omitempty"`
	Summary  string   `json:"summary"`
	Runbook  string   `json:"runbook,omitempty"`
	Signals  []string `json:"signals,omitempty"`
}

type TriageResult struct {
	Service     string   `json:"service"`
	Owner       string   `json:"owner"`
	Priority    string   `json:"priority"`
	Summary     string   `json:"summary"`
	Impact      string   `json:"impact"`
	Escalate    bool     `json:"escalate"`
	Runbook     string   `json:"runbook,omitempty"`
	Signals     []string `json:"signals,omitempty"`
	Actions     []string `json:"actions"`
	NextUpdate  string   `json:"next_update"`
	Confidence  string   `json:"confidence"`
	Assumptions []string `json:"assumptions,omitempty"`
}

func AnalyzeIncident(incident Incident) TriageResult {
	incident.Service = defaultString(incident.Service, "unknown-service")
	incident.Owner = defaultString(incident.Owner, "unassigned")
	incident.Summary = defaultString(incident.Summary, "No incident summary supplied.")

	priority, confidence := classifyPriority(incident)

	result := TriageResult{
		Service:    incident.Service,
		Owner:      incident.Owner,
		Priority:   priority,
		Summary:    incident.Summary,
		Impact:     impactFor(priority),
		Escalate:   priority == "P1" || priority == "P2",
		Runbook:    strings.TrimSpace(incident.Runbook),
		Signals:    cleanList(incident.Signals),
		Actions:    actionsFor(priority, incident),
		NextUpdate: updateCadenceFor(priority),
		Confidence: confidence,
	}

	if incident.Severity == "" {
		result.Assumptions = append(result.Assumptions, "No explicit severity was supplied; priority was inferred from the summary and signals.")
	}
	if result.Owner == "unassigned" {
		result.Assumptions = append(result.Assumptions, "No owner was supplied; assign an accountable responder before mitigation work starts.")
	}

	return result
}

func (t TriageResult) RenderText() string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "On-call triage for %s\n", t.Service)
	fmt.Fprintf(&builder, "Owner: %s\n", t.Owner)
	fmt.Fprintf(&builder, "Priority: %s\n", t.Priority)
	fmt.Fprintf(&builder, "Impact: %s\n", t.Impact)
	fmt.Fprintf(&builder, "Escalate: %t\n", t.Escalate)
	fmt.Fprintf(&builder, "Next update: %s\n", t.NextUpdate)
	fmt.Fprintf(&builder, "Confidence: %s\n\n", t.Confidence)

	fmt.Fprintf(&builder, "Summary:\n- %s\n\n", t.Summary)

	if len(t.Signals) > 0 {
		builder.WriteString("Signals:\n")
		for _, signal := range t.Signals {
			fmt.Fprintf(&builder, "- %s\n", signal)
		}
		builder.WriteString("\n")
	}

	if t.Runbook != "" {
		fmt.Fprintf(&builder, "Runbook:\n- %s\n\n", t.Runbook)
	}

	builder.WriteString("Recommended actions:\n")
	for _, action := range t.Actions {
		fmt.Fprintf(&builder, "- %s\n", action)
	}

	if len(t.Assumptions) > 0 {
		builder.WriteString("\nAssumptions:\n")
		for _, assumption := range t.Assumptions {
			fmt.Fprintf(&builder, "- %s\n", assumption)
		}
	}

	return builder.String()
}

func classifyPriority(incident Incident) (string, string) {
	if priority := priorityFromSeverity(incident.Severity); priority != "" {
		return priority, "high"
	}

	text := strings.ToLower(incident.Summary + " " + strings.Join(incident.Signals, " "))
	switch {
	case containsAny(text, "outage", "down", "unavailable", "data loss", "security", "breach", "p1", "critical"):
		return "P1", "medium"
	case containsAny(text, "degraded", "latency", "errors", "timeout", "5xx", "high", "p2"):
		return "P2", "medium"
	case containsAny(text, "warning", "elevated", "retry", "medium", "p3"):
		return "P3", "medium"
	default:
		return "P4", "low"
	}
}

func priorityFromSeverity(severity string) string {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "critical", "crit", "sev1", "severe", "p1":
		return "P1"
	case "high", "sev2", "p2":
		return "P2"
	case "medium", "med", "sev3", "p3":
		return "P3"
	case "low", "sev4", "p4":
		return "P4"
	default:
		return ""
	}
}

func impactFor(priority string) string {
	switch priority {
	case "P1":
		return "Broad customer impact or material risk; restore service first."
	case "P2":
		return "Significant degradation or partial outage; mitigate quickly."
	case "P3":
		return "Limited impact or early warning; investigate during active support."
	default:
		return "Low customer impact; handle through normal backlog or scheduled maintenance."
	}
}

func updateCadenceFor(priority string) string {
	switch priority {
	case "P1":
		return "every 15 minutes until mitigated"
	case "P2":
		return "every 30 minutes until stable"
	case "P3":
		return "hourly while investigation is active"
	default:
		return "at the next normal status checkpoint"
	}
}

func actionsFor(priority string, incident Incident) []string {
	actions := []string{
		"Confirm current customer impact with metrics, logs, and a direct health check.",
		"Assign one incident commander and one technical owner.",
	}

	if strings.TrimSpace(incident.Runbook) != "" {
		actions = append(actions, "Open the runbook and execute the safest documented mitigation first.")
	} else {
		actions = append(actions, "Locate or create a runbook entry before making risky changes.")
	}

	switch priority {
	case "P1":
		actions = append(actions,
			"Start an incident channel immediately and page the owning team.",
			"Prioritize rollback, traffic shift, or feature disablement over root-cause analysis.",
			"Prepare a customer-facing status update.",
		)
	case "P2":
		actions = append(actions,
			"Page the owning team if no responder is active within 10 minutes.",
			"Reduce blast radius before attempting a full fix.",
			"Document mitigation steps and observed recovery signals.",
		)
	case "P3":
		actions = append(actions,
			"Create a tracked investigation item with links to metrics and logs.",
			"Escalate only if impact broadens or error rates continue rising.",
		)
	default:
		actions = append(actions,
			"Track as a normal issue unless new evidence shows customer impact.",
			"Review during the next operational planning window.",
		)
	}

	return actions
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func cleanList(values []string) []string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			cleaned = append(cleaned, value)
		}
	}
	return cleaned
}

func defaultString(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}
