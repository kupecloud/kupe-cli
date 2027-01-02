package clienttest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func (f *Fake) StartJobRun(_ context.Context, job string, req client.StartJobRunRequest, key string) (*client.JobRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("StartJobRun:" + job)
	f.JobRunStarts = append(f.JobRunStarts, req)
	f.JobRunKeys = append(f.JobRunKeys, key)
	return f.StartJobRunResult, f.StartJobRunErr
}

func (f *Fake) ListJobRuns(_ context.Context, job string) ([]client.JobRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ListJobRuns:" + job)
	var items []client.JobRun
	for _, item := range f.JobRuns {
		if item.Job == job {
			items = append(items, item)
		}
	}
	return items, f.ListJobRunsErr
}

func (f *Fake) GetJobRun(_ context.Context, job, run string) (*client.JobRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("GetJobRun:" + job + "/" + run)
	if f.GetJobRunErr != nil {
		return nil, f.GetJobRunErr
	}
	if len(f.GetJobRunSeq) > 0 {
		item := f.GetJobRunSeq[0]
		f.GetJobRunSeq = f.GetJobRunSeq[1:]
		return item, nil
	}
	for _, item := range f.JobRuns {
		if item.Job == job && item.ID == run {
			return &item, nil
		}
	}
	return nil, &client.APIError{StatusCode: 404, Message: fmt.Sprintf("job run %q not found", run)}
}

func (f *Fake) CancelJobRun(_ context.Context, job, run string) (*client.JobRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("CancelJobRun:" + job + "/" + run)
	return f.CancelJobRunResult, f.CancelJobRunErr
}

// Jobs stores new jobs as Pending and records the exact create and patch bodies.
func (f *Fake) Jobs() client.ResourceAPI[client.Job, client.CreateJobRequest, client.PatchJobRequest] {
	return &store[client.Job, client.CreateJobRequest, client.PatchJobRequest]{
		f: f, kind: "Job", noun: "job",
		items: &f.JobsByName, getSeq: &f.GetJobSeq,
		listErr: &f.ListJobsErr, getErr: &f.GetJobErr, createErr: &f.CreateJobErr,
		updateErr: &f.UpdateJobErr, delErr: &f.DeleteJobErr,
		name: func(req client.CreateJobRequest) string { return req.Name },
		build: func(req client.CreateJobRequest) *client.Job {
			f.JobCreates = append(f.JobCreates, req)
			item := &client.Job{
				Name: req.Name, Cluster: req.Cluster, Namespace: req.Namespace, Image: req.Image,
				Command: req.Command, Args: req.Args, Env: req.Env, Tags: maps.Clone(req.Tags),
				Generation: 1, TimeoutSeconds: 3600, Resources: client.DefaultJobResources(),
				Status: client.JobStatus{Phase: client.PhasePending},
			}
			if req.ServiceAccountName != nil {
				item.ServiceAccountName = *req.ServiceAccountName
			}
			if req.Schedule != nil {
				item.Schedule = &client.JobSchedule{Cron: req.Schedule.Cron, TimeZone: "UTC"}
				if req.Schedule.TimeZone != nil {
					item.Schedule.TimeZone = *req.Schedule.TimeZone
				}
				if req.Schedule.Paused != nil {
					item.Schedule.Paused = *req.Schedule.Paused
				}
			}
			applyJobSettings(item, req.Resources, req.TimeoutSeconds, req.Retries, req.AllowRunInput)
			return item
		},
		apply: func(item *client.Job, req client.PatchJobRequest) {
			f.JobPatches = append(f.JobPatches, req)
			applyJobPatch(item, req)
		},
	}
}

func applyJobSettings(item *client.Job, resources *client.AppResources, timeout, retries *int64, input *bool) {
	if resources != nil {
		item.Resources = *resources
	}
	if timeout != nil {
		item.TimeoutSeconds = *timeout
	}
	if retries != nil {
		item.Retries = *retries
	}
	if input != nil {
		item.AllowRunInput = *input
	}
}

func applyJobPatch(item *client.Job, req client.PatchJobRequest) {
	if req.Tags != nil {
		item.Tags = maps.Clone(*req.Tags)
		return
	}
	item.Generation++
	if req.Image != nil {
		item.Image = *req.Image
	}
	if req.Command != nil {
		item.Command = *req.Command
	}
	if req.Args != nil {
		item.Args = *req.Args
	}
	if req.Env != nil {
		item.Env = *req.Env
	}
	if req.ServiceAccountName != nil {
		item.ServiceAccountName = ""
		if err := json.Unmarshal(req.ServiceAccountName, &item.ServiceAccountName); err != nil {
			panic(err)
		}
	}
	if req.Schedule != nil {
		if err := json.Unmarshal(req.Schedule, &item.Schedule); err != nil {
			panic(err)
		}
	}
	applyJobSettings(item, req.Resources, req.TimeoutSeconds, req.Retries, req.AllowRunInput)
}
