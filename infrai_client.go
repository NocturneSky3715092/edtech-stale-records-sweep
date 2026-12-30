package edtechsweep

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.infrai.cc"

type InfraiError struct {
	Code       string
	Message    string
	StatusCode int
}

func (e *InfraiError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code == "" {
		return e.Message
	}
	return e.Code + ": " + e.Message
}

type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code string `json:"code"`
		Hint string `json:"hint"`
	} `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClientFromEnv() (*Client, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &Client{
		baseURL: defaultBaseURL,
		apiKey:  key,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

type CronCreateRequest struct {
	CronExpr string `json:"cron_expr"`
	Task     string `json:"task"`
}

type CronCreateResponse struct {
	JobID string `json:"job_id"`
}

type StorageBucketCreateRequest struct {
	Name string `json:"name"`
}

type DeleteBatchRequest struct {
	Keys []string `json:"keys"`
}

type DeleteBatchResponse struct {
	Deleted int `json:"deleted"`
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, out any) error {
	var payload io.Reader
	if body != nil {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(body); err != nil {
			return err
		}
		payload = buf
	}

	url := strings.TrimRight(c.baseURL, "/") + path

	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, payload)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}

		bodyBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}

		var env envelope
		if err := json.Unmarshal(bodyBytes, &env); err != nil {
			if resp.StatusCode >= 500 {
				return fmt.Errorf("server error: %s", resp.Status)
			}
			return err
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			wait := retryDelay(resp.Header.Get("Retry-After"), attempt)
			time.Sleep(wait)
			continue
		}

		if !env.OK {
			code := "INFRAI_ERROR"
			msg := "request failed"
			if env.Error != nil {
				if env.Error.Code != "" {
					code = env.Error.Code
				}
				if env.Error.Hint != "" {
					msg = env.Error.Hint
				}
			}
			return &InfraiError{Code: code, Message: msg, StatusCode: resp.StatusCode}
		}

		if out != nil && len(env.Data) > 0 {
			if err := json.Unmarshal(env.Data, out); err != nil {
				return err
			}
		}
		return nil
	}

	return fmt.Errorf("request retried too many times")
}

func retryDelay(retryAfter string, attempt int) time.Duration {
	if retryAfter != "" {
		if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds > 0 {
			return time.Duration(seconds) * time.Second
		}
	}
	base := 200 * time.Millisecond
	return time.Duration(1<<attempt) * base
}

func (c *Client) CronCreate(ctx context.Context, req CronCreateRequest) (CronCreateResponse, error) {
	var out CronCreateResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/cron/create", req, &out)
	return out, err
}

// CronDelete deletes a schedule and verifies that it is absent from the job list.
func (c *Client) CronDelete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("job ID is required")
	}
	if err := c.doJSON(ctx, http.MethodDelete, "/v1/cron/delete/"+url.PathEscape(id), nil, nil); err != nil {
		return err
	}
	var jobs json.RawMessage
	if err := c.doJSON(ctx, http.MethodGet, "/v1/cron/list", nil, &jobs); err != nil {
		return fmt.Errorf("verify cron deletion: %w", err)
	}
	if bytes.Contains(jobs, []byte(strconv.Quote(id))) {
		return fmt.Errorf("cron %s is still listed after deletion", id)
	}
	return nil
}

func (c *Client) StorageBucketCreate(ctx context.Context, req StorageBucketCreateRequest) error {
	return c.doJSON(ctx, http.MethodPost, "/v1/storage/bucket/create", req, nil)
}

func (c *Client) StorageObjectDeleteBatch(ctx context.Context, bucket string, req DeleteBatchRequest) (DeleteBatchResponse, error) {
	var out DeleteBatchResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/storage/object/delete_batch/"+bucket, req, &out)
	return out, err
}
