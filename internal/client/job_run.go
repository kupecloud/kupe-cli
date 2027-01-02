package client

import (
	"context"
	"errors"
	"net/http"
)

// JobRun is one run started through Kupe.
type JobRun struct {
	ID              string       `json:"id" yaml:"id"`
	Job             string       `json:"job" yaml:"job"`
	Trigger         string       `json:"trigger" yaml:"trigger"`
	CreatedBy       string       `json:"createdBy" yaml:"createdBy"`
	CreatedAt       string       `json:"createdAt" yaml:"createdAt"`
	Input           string       `json:"input" yaml:"input"`
	CancelRequested bool         `json:"cancelRequested" yaml:"cancelRequested"`
	Status          JobRunStatus `json:"status" yaml:"status"`
}

// JobRunStatus describes the latest observation of a run.
type JobRunStatus struct {
	State      string `json:"state" yaml:"state"`
	Reason     string `json:"reason" yaml:"reason"`
	Message    string `json:"message" yaml:"message"`
	Result     string `json:"result" yaml:"result"`
	JobName    string `json:"jobName" yaml:"jobName"`
	StartTime  string `json:"startTime" yaml:"startTime"`
	EndTime    string `json:"endTime" yaml:"endTime"`
	Active     int64  `json:"active" yaml:"active"`
	Ready      int64  `json:"ready" yaml:"ready"`
	ObservedAt string `json:"observedAt" yaml:"observedAt"`
}

type StartJobRunRequest struct {
	Input string `json:"input,omitempty"`
}

// StartJobRun submits a run, or returns the existing run for the same key and input.
func (c *Client) StartJobRun(ctx context.Context, job string, req StartJobRunRequest, idempotencyKey string) (*JobRun, error) {
	var item JobRun
	opts := requestOptions{idempotencyKey: idempotencyKey, noRedirect: true}
	if _, err := c.requestWithOptions(ctx, http.MethodPost, c.tenantPath("jobs", job, "runs"), "", req, &item, opts); err != nil {
		return nil, err
	}
	if item.ID == "" {
		return nil, errors.New("missing run id in response")
	}
	return &item, nil
}

// ListJobRuns returns the job's runs in the order supplied by the API.
func (c *Client) ListJobRuns(ctx context.Context, job string) ([]JobRun, error) {
	var resp struct {
		Items []JobRun `json:"items"`
	}
	if _, err := c.request(ctx, http.MethodGet, c.tenantPath("jobs", job, "runs"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// GetJobRun reads the current state and result of a run.
func (c *Client) GetJobRun(ctx context.Context, job, run string) (*JobRun, error) {
	var item JobRun
	if _, err := c.request(ctx, http.MethodGet, c.tenantPath("jobs", job, "runs", run), nil, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// CancelJobRun requests cancellation and returns the current state.
func (c *Client) CancelJobRun(ctx context.Context, job, run string) (*JobRun, error) {
	var item JobRun
	path := c.tenantPath("jobs", job, "runs", run, "cancel")
	if _, err := c.requestWithOptions(ctx, http.MethodPost, path, "", nil, &item, requestOptions{noRedirect: true}); err != nil {
		return nil, err
	}
	return &item, nil
}
