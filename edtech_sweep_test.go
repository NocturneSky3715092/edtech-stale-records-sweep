package edtechsweep

import (
	"reflect"
	"testing"
	"time"
)

func TestSelectStaleRecords(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	submitted := now.Add(-24 * time.Hour)

	records := []CourseRecord{
		{
			CourseID:          "course-live-1",
			LearnerID:         "learner-a",
			EducatorID:        "edu-1",
			DeliveryMode:      "live",
			CourseEndsAt:      now.Add(24 * time.Hour),
			LearnerDeadlineAt: now.Add(48 * time.Hour),
			EducatorReportKey: "reports/course-live-1/learner-a.json",
		},
		{
			CourseID:          "course-async-1",
			LearnerID:         "learner-b",
			EducatorID:        "edu-2",
			DeliveryMode:      "async",
			CourseEndsAt:      now.Add(-72 * time.Hour),
			LearnerDeadlineAt: now.Add(-48 * time.Hour),
			SubmittedAt:       &submitted,
			EducatorReportKey: "reports/course-async-1/learner-b.json",
		},
		{
			CourseID:          "course-live-2",
			LearnerID:         "learner-c",
			EducatorID:        "edu-3",
			DeliveryMode:      "live",
			CourseEndsAt:      now.Add(-96 * time.Hour),
			LearnerDeadlineAt: now.Add(-72 * time.Hour),
			EducatorReportKey: "reports/course-live-2/learner-c.json",
		},
		{
			CourseID:          "course-async-2",
			LearnerID:         "learner-d",
			EducatorID:        "edu-4",
			DeliveryMode:      "async",
			CourseEndsAt:      now.Add(-120 * time.Hour),
			LearnerDeadlineAt: now.Add(-24 * time.Hour),
			EducatorReportKey: "reports/course-async-2/learner-d.json",
		},
	}

	tests := []struct {
		name          string
		now           time.Time
		records       []CourseRecord
		wantLearners  []string
		wantDeleteKey []string
	}{
		{
			name:          "selects only overdue unsubmitted records with report files",
			now:           now,
			records:       records,
			wantLearners:  []string{"learner-c", "learner-d"},
			wantDeleteKey: []string{"reports/course-live-2/learner-c.json", "reports/course-async-2/learner-d.json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SelectStaleRecords(tt.now, tt.records)
			report := BuildSweepReport(got)

			if report.StaleCount != 2 {
				t.Fatalf("stale_count = %d, want 2", report.StaleCount)
			}
			if !reflect.DeepEqual(report.LearnerIDs, tt.wantLearners) {
				t.Fatalf("learner ids = %v, want %v", report.LearnerIDs, tt.wantLearners)
			}
			if !reflect.DeepEqual(report.DeleteKeys, tt.wantDeleteKey) {
				t.Fatalf("delete keys = %v, want %v", report.DeleteKeys, tt.wantDeleteKey)
			}
		})
	}
}
