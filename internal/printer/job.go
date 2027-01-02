package printer

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/ux"
)

// Job shows variable sources in tables. Structured output carries the API response.
var Job = Resource[client.Job]{
	Columns:       jobColumns,
	DetailColumns: jobDetails,
	Name:          func(j *client.Job) string { return j.Name },
}

func jobColumns(color bool) Columns {
	return Columns{
		{Name: "NAME", Get: func(v any) string { return rowOf[client.Job](v).Name }},
		{Name: "CLUSTER", Get: func(v any) string { return rowOf[client.Job](v).Cluster }},
		{Name: "NAMESPACE", Get: func(v any) string { return rowOf[client.Job](v).Namespace }},
		{Name: "SCHEDULE", Get: func(v any) string { return jobSchedule(rowOf[client.Job](v).Schedule, false) }},
		{Name: "PHASE", Get: func(v any) string { return ux.ColorPhase(rowOf[client.Job](v).Status.Phase, color) }},
		{Name: "AGE", Get: func(v any) string { return ageFromRFC3339(rowOf[client.Job](v).CreatedAt) }},
		{Name: "IMAGE", Wide: true, Get: func(v any) string { return rowOf[client.Job](v).Image }},
		{Name: "SERVICE ACCOUNT", Wide: true, Get: func(v any) string { return jobAccount(rowOf[client.Job](v)) }},
	}
}

func jobDetails(color bool) Columns {
	var cols Columns
	add := func(label string, get func(*client.Job) string) {
		cols = append(cols, Column{Name: label, Get: func(v any) string { return get(rowOf[client.Job](v)) }})
	}
	add("Name", func(j *client.Job) string { return j.Name })
	add("Phase", func(j *client.Job) string { return ux.ColorPhase(j.Status.Phase, color) })
	add("Message", func(j *client.Job) string { return j.ReadyCondition().Message })
	add("Cluster", func(j *client.Job) string { return j.Cluster })
	add("Namespace", func(j *client.Job) string { return j.Namespace })
	add("Image", func(j *client.Job) string { return j.Image })
	add("Command", func(j *client.Job) string { return jobWords(j.Command) })
	add("Args", func(j *client.Job) string { return jobWords(j.Args) })
	add("Variables", func(j *client.Job) string { return jobVariables(j.Env) })
	add("Service Account", jobAccount)
	add("Requests", func(j *client.Job) string { return jobQuantities(j.Resources.Requests) })
	add("Limits", func(j *client.Job) string { return jobQuantities(j.Resources.Limits) })
	add("Time Limit", func(j *client.Job) string {
		duration := (time.Duration(j.TimeoutSeconds) * time.Second).String()
		if j.TimeoutSeconds%60 == 0 {
			duration = strings.TrimSuffix(duration, "0s")
			if j.TimeoutSeconds%3600 == 0 {
				duration = strings.TrimSuffix(duration, "0m")
			}
		}
		return duration
	})
	add("Retries", func(j *client.Job) string { return strconv.FormatInt(j.Retries, 10) })
	add("Run Input", func(j *client.Job) string { return onOff(j.AllowRunInput) })
	add("Schedule", func(j *client.Job) string { return jobSchedule(j.Schedule, true) })
	add("Created", func(j *client.Job) string { return createdWithAge(j.CreatedAt) })
	return append(cols, tagsColumn(false, func(v any) (map[string]string, map[string]string) {
		j := rowOf[client.Job](v)
		return j.Tags, j.PlatformTags
	}))
}

func jobWords(words []string) string {
	if len(words) == 0 {
		return "-"
	}
	quoted := make([]string, len(words))
	for i, word := range words {
		quoted[i] = quoteTagControl(word)
	}
	return strings.Join(quoted, " ")
}

func jobQuantities(q client.AppQuantities) string {
	return fmt.Sprintf("%s CPU, %s memory", q.CPU, q.Memory)
}

func jobAccount(j *client.Job) string {
	if j.ServiceAccountName == "" {
		return "No cluster access"
	}
	return j.ServiceAccountName
}

func jobSchedule(s *client.JobSchedule, detail bool) string {
	if s == nil {
		return "-"
	}
	text := s.Cron
	if detail {
		text += " (" + s.TimeZone + ")"
	}
	if s.Paused {
		text += " (paused)"
	}
	return text
}

func jobVariables(env []client.JobEnv) string {
	if len(env) == 0 {
		return "-"
	}
	names := make([]string, 0, len(env))
	for _, e := range env {
		source := "value"
		if e.ValueFrom != nil {
			ref := e.ValueFrom.SecretKeyRef
			source = fmt.Sprintf("Secret %s, key %s", ref.Name, ref.Key)
		}
		names = append(names, e.Name+" ("+source+")")
	}
	return strings.Join(names, ", ")
}
