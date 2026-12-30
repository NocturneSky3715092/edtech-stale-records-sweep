package edtechsweep

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCronDeleteVerifiesRemoval(t *testing.T) {
	for _, remains := range []bool{false, true} {
		t.Run(fmt.Sprint(remains), func(t *testing.T) {
			deleted, listed := false, false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodDelete && r.URL.Path == "/v1/cron/delete/cron_test":
					deleted = true
					fmt.Fprint(w, `{"ok":true,"data":{}}`)
				case r.Method == http.MethodGet && r.URL.Path == "/v1/cron/list":
					listed = true
					if !deleted {
						t.Error("listed before deleting")
					}
					if remains {
						fmt.Fprint(w, `{"ok":true,"data":{"jobs":[{"job_id":"cron_test"}]}}`)
					} else {
						fmt.Fprint(w, `{"ok":true,"data":{"jobs":[]}}`)
					}
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					http.Error(w, "unexpected request", http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := &Client{baseURL: server.URL, apiKey: "test", httpClient: server.Client()}
			err := client.CronDelete(context.Background(), "cron_test")
			if (err != nil) != remains {
				t.Fatalf("CronDelete error = %v, remains = %v", err, remains)
			}
			if !deleted || !listed {
				t.Fatal("delete and verification must both run")
			}
		})
	}
}
