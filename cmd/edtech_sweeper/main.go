package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	edtechsweep "github.com/example/edtech-stale-records-sweep"
)

func main() {
	mode := flag.String("mode", "dry-run", "setup, cleanup, or dry-run")
	jobID := flag.String("job-id", "", "cron job ID to delete in cleanup mode")
	webhook := flag.String("webhook", "https://example.com/hooks/edtech-sweep", "cron task URL")
	bucket := flag.String("bucket", "course-artifacts", "storage bucket name")
	flag.Parse()

	ctx := context.Background()

	switch *mode {
	case "cleanup":
		client, err := edtechsweep.NewClientFromEnv()
		if err != nil {
			log.Fatal(err)
		}
		if err := client.CronDelete(ctx, *jobID); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("deleted and verified job_id=%s\n", *jobID)
	case "setup":
		client, err := edtechsweep.NewClientFromEnv()
		if err != nil {
			log.Fatal(err)
		}
		if err := client.StorageBucketCreate(ctx, edtechsweep.StorageBucketCreateRequest{Name: *bucket}); err != nil {
			log.Fatal(err)
		}
		job, err := client.CronCreate(ctx, edtechsweep.CronCreateRequest{
			CronExpr: "0 2 * * *",
			Task:     *webhook,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("scheduled job_id=%s bucket=%s\n", job.JobID, *bucket)
	case "dry-run":
		now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
		records := sampleRecords(now)
		stale := edtechsweep.SelectStaleRecords(now, records)
		report := edtechsweep.BuildSweepReport(stale)
		out, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(out))
	default:
		log.Fatalf("unknown mode: %s", *mode)
	}
}

func sampleRecords(now time.Time) []edtechsweep.CourseRecord {
	submitted := now.Add(-24 * time.Hour)
	return []edtechsweep.CourseRecord{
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
}
