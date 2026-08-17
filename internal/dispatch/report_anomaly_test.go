package dispatch

import (
	"testing"

	"microgrid-ops/internal/workorder"
)

// TestReportAnomalyWithoutDetection covers the inspector-side contract for an
// out-of-order call: submitting an anomaly report for an inspection that has no
// detected anomaly must be refused with an error, must leave the order state
// untouched, and must not crash the service.
func TestReportAnomalyWithoutDetection(t *testing.T) {
	orch := newTestOrchestrator()
	registerCabin(orch, "C-20")

	wo, err := orch.CreateInspectionOrder("C-20", "insp-1", workorder.PriorityNormal)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if wo.State != workorder.StateInProgress {
		t.Fatalf("state = %s, want in_progress", wo.State)
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("reporting an anomaly before any detection crashed: %v", r)
		}
	}()

	got, err := orch.ReportAnomaly(wo.ID, "smells burnt but no reading taken")
	if err == nil {
		t.Fatalf("expected an error when no anomaly was detected, got order %+v", got)
	}

	after, err := orch.Orders().Get(wo.ID)
	if err != nil {
		t.Fatalf("get after refused report: %v", err)
	}
	if after.State != workorder.StateInProgress {
		t.Fatalf("state after refused report = %s, want in_progress", after.State)
	}
	if after.Anomaly != nil {
		t.Fatalf("anomaly info = %+v, want none", after.Anomaly)
	}

	// Control: once an anomaly is detected the report is accepted.
	if _, err := orch.DetectAnomaly(wo.ID, 50.0, false, true); err != nil {
		t.Fatalf("detect: %v", err)
	}
	reported, err := orch.ReportAnomaly(wo.ID, "temperature exceeded the limit")
	if err != nil {
		t.Fatalf("report after detection: %v", err)
	}
	if reported.State != workorder.StateAnomalyReported {
		t.Fatalf("state = %s, want anomaly_reported", reported.State)
	}
}
