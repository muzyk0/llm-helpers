package health

import (
	"context"
	"errors"
	"testing"
)

func TestReportMarksCriticalFailureAsNotReady(t *testing.T) {
	svc := New()
	svc.Add("ok", true, func(context.Context) error { return nil })
	svc.Add("fail", true, func(context.Context) error { return errors.New("boom") })

	report := svc.Report(context.Background())

	if report.Status != "not_ready" {
		t.Fatalf("unexpected status: %s", report.Status)
	}
	if len(report.Checks) != 2 {
		t.Fatalf("unexpected checks: %d", len(report.Checks))
	}
}
