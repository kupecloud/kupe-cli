package client

import "encoding/json"

// JobCodeUnavailable is the refusal when the platform has jobs switched off.
const JobCodeUnavailable = "jobs_unavailable"

// Jobs is the tenant's job collection.
func (c *Client) Jobs() ResourceAPI[Job, CreateJobRequest, PatchJobRequest] {
	return newResource[Job, CreateJobRequest, PatchJobRequest](c, "jobs")
}

// DefaultJobResources supplies the other quantities when a create sets only
// some of them. With no resource flags the server supplies these defaults.
func DefaultJobResources() AppResources {
	return AppResources{
		Requests: AppQuantities{CPU: "50m", Memory: "64Mi"},
		Limits:   AppQuantities{CPU: "1", Memory: "512Mi"},
	}
}

type Job struct {
	Name               string            `json:"name" yaml:"name"`
	UID                string            `json:"uid" yaml:"uid"`
	Generation         int64             `json:"generation" yaml:"generation"`
	ResourceVersion    string            `json:"resourceVersion" yaml:"resourceVersion"`
	CreatedAt          string            `json:"createdAt" yaml:"createdAt"`
	Cluster            string            `json:"cluster" yaml:"cluster"`
	Namespace          string            `json:"namespace" yaml:"namespace"`
	Image              string            `json:"image" yaml:"image"`
	Command            []string          `json:"command" yaml:"command"`
	Args               []string          `json:"args" yaml:"args"`
	Env                []JobEnv          `json:"env" yaml:"env"`
	ServiceAccountName string            `json:"serviceAccountName" yaml:"serviceAccountName"`
	Resources          AppResources      `json:"resources" yaml:"resources"`
	TimeoutSeconds     int64             `json:"timeoutSeconds" yaml:"timeoutSeconds"`
	Retries            int64             `json:"retries" yaml:"retries"`
	AllowRunInput      bool              `json:"allowRunInput" yaml:"allowRunInput"`
	Schedule           *JobSchedule      `json:"schedule" yaml:"schedule"`
	Status             JobStatus         `json:"status" yaml:"status"`
	Tags               map[string]string `json:"tags" yaml:"tags"`
	PlatformTags       map[string]string `json:"platformTags,omitempty" yaml:"platformTags,omitempty"`
}

type JobStatus struct {
	Phase              string      `json:"phase" yaml:"phase"`
	ObservedGeneration int64       `json:"observedGeneration" yaml:"observedGeneration"`
	CronJob            string      `json:"cronJob" yaml:"cronJob"`
	Conditions         []Condition `json:"conditions" yaml:"conditions"`
}

// ReadyCondition reports the outcome of the last apply, including failed applies
// that leave status.observedGeneration behind.
func (j *Job) ReadyCondition() Condition {
	for _, condition := range j.Status.Conditions {
		if condition.Type == "Ready" {
			return condition
		}
	}
	return Condition{}
}

type JobEnv struct {
	Name      string        `json:"name" yaml:"name"`
	Value     *string       `json:"value,omitempty" yaml:"value,omitempty"`
	ValueFrom *JobValueFrom `json:"valueFrom,omitempty" yaml:"valueFrom,omitempty"`
}

type JobValueFrom struct {
	SecretKeyRef JobSecretKeyRef `json:"secretKeyRef" yaml:"secretKeyRef"`
}

type JobSecretKeyRef struct {
	Name string `json:"name" yaml:"name"`
	Key  string `json:"key" yaml:"key"`
}

type JobSchedule struct {
	Cron     string `json:"cron" yaml:"cron"`
	TimeZone string `json:"timeZone" yaml:"timeZone"`
	Paused   bool   `json:"paused" yaml:"paused"`
}

type CreateJobSchedule struct {
	Cron     string  `json:"cron" yaml:"cron"`
	TimeZone *string `json:"timeZone,omitempty" yaml:"timeZone,omitempty"`
	Paused   *bool   `json:"paused,omitempty" yaml:"paused,omitempty"`
}

type CreateJobRequest struct {
	Name               string             `json:"name" yaml:"name"`
	Cluster            string             `json:"cluster" yaml:"cluster"`
	Namespace          string             `json:"namespace" yaml:"namespace"`
	Image              string             `json:"image" yaml:"image"`
	Command            []string           `json:"command,omitempty" yaml:"command,omitempty"`
	Args               []string           `json:"args,omitempty" yaml:"args,omitempty"`
	Env                []JobEnv           `json:"env,omitempty" yaml:"env,omitempty"`
	ServiceAccountName *string            `json:"serviceAccountName,omitempty" yaml:"serviceAccountName,omitempty"`
	Resources          *AppResources      `json:"resources,omitempty" yaml:"resources,omitempty"`
	TimeoutSeconds     *int64             `json:"timeoutSeconds,omitempty" yaml:"timeoutSeconds,omitempty"`
	Retries            *int64             `json:"retries,omitempty" yaml:"retries,omitempty"`
	AllowRunInput      *bool              `json:"allowRunInput,omitempty" yaml:"allowRunInput,omitempty"`
	Schedule           *CreateJobSchedule `json:"schedule,omitempty" yaml:"schedule,omitempty"`
	Tags               map[string]string  `json:"tags,omitempty" yaml:"tags,omitempty"`
}

// PatchJobRequest distinguishes omitted fields from empty lists and explicit
// nulls. A pause sends only schedule.paused, even while jobs are switched off.
type PatchJobRequest struct {
	Image              *string            `json:"image,omitempty" yaml:"image,omitempty"`
	Command            *[]string          `json:"command,omitempty" yaml:"command,omitempty"`
	Args               *[]string          `json:"args,omitempty" yaml:"args,omitempty"`
	Env                *[]JobEnv          `json:"env,omitempty" yaml:"env,omitempty"`
	ServiceAccountName json.RawMessage    `json:"serviceAccountName,omitempty" yaml:"serviceAccountName,omitempty"`
	Resources          *AppResources      `json:"resources,omitempty" yaml:"resources,omitempty"`
	TimeoutSeconds     *int64             `json:"timeoutSeconds,omitempty" yaml:"timeoutSeconds,omitempty"`
	Retries            *int64             `json:"retries,omitempty" yaml:"retries,omitempty"`
	AllowRunInput      *bool              `json:"allowRunInput,omitempty" yaml:"allowRunInput,omitempty"`
	Schedule           json.RawMessage    `json:"schedule,omitempty" yaml:"schedule,omitempty"`
	Tags               *map[string]string `json:"tags,omitempty" yaml:"tags,omitempty"`
}
