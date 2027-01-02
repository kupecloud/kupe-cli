package client

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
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

var (
	jobNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	runIDPattern   = regexp.MustCompile(`^run-[a-f0-9]{16}$`)
)

// ValidateJobRunPath checks the job and optional run before either can be
// interpreted as a path segment by an HTTP router.
func ValidateJobRunPath(job string, run ...string) error {
	if len(job) > 40 || !jobNamePattern.MatchString(job) {
		return errors.New("job name must be a DNS label of at most 40 characters without --")
	}
	if len(run) > 0 && !runIDPattern.MatchString(run[0]) {
		return errors.New("invalid run id")
	}
	return nil
}

func (c *Client) jobRunPath(job string, run ...string) (string, error) {
	if err := ValidateJobRunPath(job, run...); err != nil {
		return "", &RequestNotSentError{Err: err}
	}
	return c.tenantPath(append([]string{"jobs", job, "runs"}, run...)...), nil
}

func (r *JobRun) validate(job, id string) error {
	if r.Job != job || !runIDPattern.MatchString(r.ID) || (id != "" && r.ID != id) {
		return errors.New("invalid job run identity in response")
	}
	if strings.TrimSpace(r.Status.State) == "" {
		return errors.New("missing run state in response")
	}
	return nil
}

// StartJobRun submits a run, or returns the existing run for the same key and input.
func (c *Client) StartJobRun(ctx context.Context, job string, req StartJobRunRequest, idempotencyKey string) (*JobRun, error) {
	path, err := c.jobRunPath(job)
	if err != nil {
		return nil, err
	}
	var item JobRun
	opts := requestOptions{
		idempotencyKey: idempotencyKey, noReplay: true, noRedirect: true,
		validateResponse: func() error { return item.validate(job, "") },
	}
	if _, err := c.requestWithOptions(ctx, http.MethodPost, path, "", req, &item, opts); err != nil {
		return nil, err
	}
	return &item, nil
}

// ListJobRuns returns the job's runs in the order supplied by the API.
func (c *Client) ListJobRuns(ctx context.Context, job string) ([]JobRun, error) {
	path, err := c.jobRunPath(job)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []JobRun `json:"items"`
	}
	opts := requestOptions{noRedirect: true, validateResponse: func() error {
		if resp.Items == nil {
			return errors.New("missing job runs in response")
		}
		for i := range resp.Items {
			if err := resp.Items[i].validate(job, ""); err != nil {
				return err
			}
		}
		return nil
	}}
	if _, err := c.requestWithOptions(ctx, http.MethodGet, path, "", nil, &resp, opts); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// GetJobRun reads the current state and result of a run.
func (c *Client) GetJobRun(ctx context.Context, job, run string) (*JobRun, error) {
	return c.jobRun(ctx, job, run, http.MethodGet)
}

// CancelJobRun requests cancellation and returns the current state.
func (c *Client) CancelJobRun(ctx context.Context, job, run string) (*JobRun, error) {
	return c.jobRun(ctx, job, run, http.MethodPost)
}

func (c *Client) jobRun(ctx context.Context, job, run, method string) (*JobRun, error) {
	path, err := c.jobRunPath(job, run)
	if err != nil {
		return nil, err
	}
	if method == http.MethodPost {
		path += "/cancel"
	}
	var item JobRun
	opts := requestOptions{
		noRedirect: true, noReplay: method == http.MethodPost,
		validateResponse: func() error { return item.validate(job, run) },
	}
	if _, err := c.requestWithOptions(ctx, method, path, "", nil, &item, opts); err != nil {
		return nil, err
	}
	return &item, nil
}
