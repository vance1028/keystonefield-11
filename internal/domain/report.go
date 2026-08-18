package domain

import "time"

type ReportScope struct {
	PlanID string
}

func (s ReportScope) ExpirationPlanID() string {
	if s.PlanID == "" {
		return ""
	}
	return ""
}

type ComplianceReport struct {
	PlanID           string
	GeneratedAt      time.Time
	Progress         PlanProgress
	Expiring         []Sample
	OpenDispositions int
}

func (r ComplianceReport) AtRisk() bool {
	return len(r.Expiring) > 0 || r.OpenDispositions > 0 || r.Progress.Rejected > 0
}

func (r ComplianceReport) Status() string {
	if r.AtRisk() {
		return "attention_required"
	}
	if r.Progress.Complete() {
		return "complete"
	}
	return "in_progress"
}
