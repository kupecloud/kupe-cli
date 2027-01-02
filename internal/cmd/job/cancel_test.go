package job

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestCancel_Result(t *testing.T) {
	for _, tc := range []struct{ state, message string }{
		{"Running", "is being cancelled"},
		{"Cancelled", "is already cancelled"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			fake := clienttest.New()
			item := testRun(tc.state)
			item.CancelRequested = true
			fake.CancelJobRunResult = item
			out, _, err := run(factoryWith(t, fake), "cancel", "nightly-report", runID)
			if err != nil || out != "run "+runID+" "+tc.message+"\n" {
				t.Fatalf("out = %q, err = %v", out, err)
			}
			out, _, err = run(factoryWith(t, fake), "cancel", "nightly-report", runID, "-o", "json")
			var got client.JobRun
			if err != nil || json.Unmarshal([]byte(out), &got) != nil || got != *item {
				t.Fatalf("out = %q, err = %v", out, err)
			}
		})
	}
}

func TestCancel_Finished(t *testing.T) {
	fake := clienttest.New()
	fake.CancelJobRunErr = &client.APIError{StatusCode: 409, Code: "JOB_RUN_FINISHED", Message: "this run has already finished"}
	_, _, err := run(factoryWith(t, fake), "cancel", "nightly-report", runID)
	if cli.ExitCode(err) != 5 || err.Error() != "this run has already finished" {
		t.Fatalf("err = %v", err)
	}
}

func TestRun_ReadAndCancelFailures(t *testing.T) {
	for _, failure := range []error{errors.New("connection refused"), &client.APIError{StatusCode: 500}} {
		fake := clienttest.New()
		fake.ListJobRunsErr, fake.GetJobRunErr, fake.CancelJobRunErr = failure, failure, failure
		for _, args := range [][]string{{"runs", "report"}, {"runs", "report", runID}, {"cancel", "report", runID}} {
			_, _, err := run(factoryWith(t, fake), args...)
			if cli.ExitCode(err) != 7 || !errors.Is(err, failure) {
				t.Fatalf("%v: %v", args, err)
			}
		}
	}
}
