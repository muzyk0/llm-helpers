package health

import (
	"context"
	"sync"
)

type Check struct {
	Name     string
	Critical bool
	Check    func(context.Context) error
}

type CheckResult struct {
	Name     string `json:"name"`
	Critical bool   `json:"critical"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}

type Report struct {
	Status string        `json:"status"`
	Checks []CheckResult `json:"checks"`
}

type Service struct {
	mu     sync.RWMutex
	checks []Check
}

func New() *Service {
	return &Service{}
}

func (s *Service) Add(name string, critical bool, fn func(context.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.checks = append(s.checks, Check{
		Name:     name,
		Critical: critical,
		Check:    fn,
	})
}

func (s *Service) Report(ctx context.Context) Report {
	s.mu.RLock()
	checks := append([]Check(nil), s.checks...)
	s.mu.RUnlock()

	report := Report{
		Status: "ready",
		Checks: make([]CheckResult, 0, len(checks)),
	}

	for _, check := range checks {
		result := CheckResult{
			Name:     check.Name,
			Critical: check.Critical,
			Status:   "ok",
		}
		if err := check.Check(ctx); err != nil {
			result.Status = "failed"
			result.Error = err.Error()
			if check.Critical {
				report.Status = "not_ready"
			}
		}
		report.Checks = append(report.Checks, result)
	}

	return report
}
