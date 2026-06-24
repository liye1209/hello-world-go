package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type stringList []string

func (s *stringList) String() string {
	return strings.Join(*s, ", ")
}

func (s *stringList) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	*s = append(*s, value)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	var signals stringList

	fs := flag.NewFlagSet("on-call-agent", flag.ContinueOnError)
	fs.SetOutput(stderr)

	service := fs.String("service", "unknown-service", "service or system affected by the incident")
	owner := fs.String("owner", "unassigned", "team or person responsible for the service")
	severity := fs.String("severity", "", "severity hint: critical, high, medium, low, p1, p2, p3, or p4")
	summary := fs.String("summary", "", "short incident summary")
	runbook := fs.String("runbook", "", "optional runbook URL")
	jsonOutput := fs.Bool("json", false, "print the triage result as JSON")
	fs.Var(&signals, "signal", "observed signal; repeat this flag for multiple signals")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	incident := Incident{
		Service:  *service,
		Owner:    *owner,
		Severity: *severity,
		Summary:  *summary,
		Runbook:  *runbook,
		Signals:  []string(signals),
	}

	triage := AnalyzeIncident(incident)
	if *jsonOutput {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(triage); err != nil {
			fmt.Fprintf(stderr, "failed to encode triage result: %v\n", err)
			return 1
		}
		return 0
	}

	fmt.Fprint(stdout, triage.RenderText())
	return 0
}
