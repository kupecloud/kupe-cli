package printer

import (
	"strconv"
	"time"

	"github.com/kupecloud/kupe-cli/internal/client"
)

var JobRun = Resource[client.JobRun]{
	Columns:       jobRunColumns,
	DetailColumns: jobRunDetails,
	Name:          func(r *client.JobRun) string { return r.ID },
}

func jobRunColumns(_ bool) Columns {
	now := time.Now()
	return Columns{
		{Name: "RUN", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).ID) }},
		{Name: "STATE", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.State) }},
		{Name: "STARTED BY", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).CreatedBy) }},
		{Name: "CREATED", Get: func(v any) string { return ageFromRFC3339(rowOf[client.JobRun](v).CreatedAt) }},
		{Name: "DURATION", Get: func(v any) string { return jobRunDuration(rowOf[client.JobRun](v).Status, now) }},
		{Name: "MESSAGE", Get: func(v any) string {
			message := rowOf[client.JobRun](v).Status.Message
			if message == "" {
				return "-"
			}
			return quoteControl(message)
		}},
	}
}

func jobRunDuration(status client.JobRunStatus, now time.Time) string {
	start, err := time.Parse(time.RFC3339, status.StartTime)
	if err != nil {
		return "-"
	}
	if status.EndTime != "" {
		now, err = time.Parse(time.RFC3339, status.EndTime)
		if err != nil {
			return "-"
		}
	}
	return shortDuration(now.Sub(start))
}

// JobRunOutcome is the compact result of waiting for a run.
func JobRunOutcome() Columns {
	return Columns{
		{Name: "Run", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).ID) }},
		{Name: "State", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.State) }},
		{Name: "Reason", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.Reason) }},
		{Name: "Message", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.Message) }},
		{Name: "Result", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.Result) }},
	}
}

func jobRunDetails(_ bool) Columns {
	cols := JobRunOutcome()
	return append(cols,
		Column{Name: "Job", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Job) }},
		Column{Name: "Trigger", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Trigger) }},
		Column{Name: "Started By", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).CreatedBy) }},
		Column{Name: "Created", Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).CreatedAt) }},
		Column{Name: "Duration", Get: func(v any) string { return jobRunDuration(rowOf[client.JobRun](v).Status, time.Now()) }},
		Column{Name: "Input", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Input) }},
		Column{Name: "Cancel Requested", Get: func(v any) string { return strconv.FormatBool(rowOf[client.JobRun](v).CancelRequested) }},
		Column{Name: "Job Name", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.JobName) }},
		Column{Name: "Start Time", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.StartTime) }},
		Column{Name: "End Time", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.EndTime) }},
		Column{Name: "Active", Get: func(v any) string { return strconv.FormatInt(rowOf[client.JobRun](v).Status.Active, 10) }},
		Column{Name: "Ready", Get: func(v any) string { return strconv.FormatInt(rowOf[client.JobRun](v).Status.Ready, 10) }},
		Column{Name: "Observed At", OmitEmpty: true, Get: func(v any) string { return quoteControl(rowOf[client.JobRun](v).Status.ObservedAt) }},
	)
}
