package edtechsweep

import "time"

type CourseRecord struct {
	CourseID            string
	LearnerID           string
	EducatorID          string
	DeliveryMode        string
	CourseEndsAt        time.Time
	LearnerDeadlineAt   time.Time
	SubmittedAt         *time.Time
	EducatorReportKey   string
}

type StaleRecord struct {
	CourseID          string
	LearnerID         string
	EducatorID        string
	EducatorReportKey string
	Reason            string
}

type SweepReport struct {
	Checked       int
	StaleCount    int
	LearnerIDs    []string
	DeleteKeys    []string
	EducatorIDs   []string
}

func SelectStaleRecords(now time.Time, records []CourseRecord) []StaleRecord {
	stale := make([]StaleRecord, 0)
	for _, r := range records {
		if !r.CourseEndsAt.Before(now) {
			continue
		}
		if !r.LearnerDeadlineAt.Before(now) {
			continue
		}
		if r.SubmittedAt != nil {
			continue
		}
		if r.EducatorReportKey == "" {
			continue
		}
		stale = append(stale, StaleRecord{
			CourseID:          r.CourseID,
			LearnerID:         r.LearnerID,
			EducatorID:        r.EducatorID,
			EducatorReportKey: r.EducatorReportKey,
			Reason:            "course ended, deadline passed, no submission",
		})
	}
	return stale
}

func BuildSweepReport(records []StaleRecord) SweepReport {
	report := SweepReport{
		Checked:    len(records),
		LearnerIDs: make([]string, 0, len(records)),
		DeleteKeys: make([]string, 0, len(records)),
		EducatorIDs: make([]string, 0, len(records)),
	}
	for _, r := range records {
		report.LearnerIDs = append(report.LearnerIDs, r.LearnerID)
		report.DeleteKeys = append(report.DeleteKeys, r.EducatorReportKey)
		report.EducatorIDs = append(report.EducatorIDs, r.EducatorID)
	}
	report.StaleCount = len(records)
	return report
}
