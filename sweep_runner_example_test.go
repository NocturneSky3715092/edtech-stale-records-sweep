package edtechsweep

import (
	"context"
	"testing"
)

type deleteBatchClient interface {
	StorageObjectDeleteBatch(ctx context.Context, bucket string, req DeleteBatchRequest) (DeleteBatchResponse, error)
}

func RunDeletion(ctx context.Context, client deleteBatchClient, bucket string, report SweepReport) (DeleteBatchResponse, error) {
	return client.StorageObjectDeleteBatch(ctx, bucket, DeleteBatchRequest{Keys: report.DeleteKeys})
}

func TestRunDeletionUsesReportKeys(t *testing.T) {
	report := SweepReport{
		DeleteKeys: []string{"reports/course-live-2/learner-c.json", "reports/course-async-2/learner-d.json"},
	}
	fake := &fakeDeleteClient{}

	_, err := RunDeletion(context.Background(), fake, "course-artifacts", report)
	if err != nil {
		t.Fatal(err)
	}
	if fake.bucket != "course-artifacts" {
		t.Fatalf("bucket = %s, want course-artifacts", fake.bucket)
	}
	if len(fake.req.Keys) != 2 {
		t.Fatalf("keys = %d, want 2", len(fake.req.Keys))
	}
}

type fakeDeleteClient struct {
	bucket string
	req    DeleteBatchRequest
}

func (f *fakeDeleteClient) StorageObjectDeleteBatch(_ context.Context, bucket string, req DeleteBatchRequest) (DeleteBatchResponse, error) {
	f.bucket = bucket
	f.req = req
	return DeleteBatchResponse{Deleted: len(req.Keys)}, nil
}
