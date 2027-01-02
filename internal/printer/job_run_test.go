package printer

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestJobRunControls(t *testing.T) {
	item := client.JobRun{
		ID: "run-0a1b2c3d4e5f6071", CreatedBy: "ana@example.org", Input: "full\n",
		Status: client.JobRunStatus{State: "Failed", Message: "bad\rline", Result: "\x1b[31mred\x1b[0m"},
	}
	io, out, _ := cli.Test()
	if err := JobRun.One(io, &Format{Kind: Table}, &item); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(out.String(), "\x1b\r") || !strings.Contains(out.String(), `"full\n"`) ||
		!strings.Contains(out.String(), `"\x1b[31mred\x1b[0m"`) || !strings.Contains(out.String(), `"bad\rline"`) {
		t.Fatalf("details = %q", out)
	}
	out.Reset()
	if err := JobRun.List(io, &Format{Kind: Table}, []client.JobRun{item}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\r") || !strings.Contains(out.String(), `"bad\rline"`) {
		t.Fatalf("list = %q", out)
	}
	out.Reset()
	if err := JobRun.One(io, &Format{Kind: JSON}, &item); err != nil {
		t.Fatal(err)
	}
	var got client.JobRun
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got != item {
		t.Fatalf("json = %q, err = %v", out, err)
	}
}

func TestJobRunDuration(t *testing.T) {
	now := time.Date(2026, 12, 30, 10, 0, 34, 0, time.UTC)
	for _, tc := range []struct{ start, end, want string }{
		{"", "", "-"},
		{"2026-12-30T10:00:02Z", "", "32s"},
		{"2026-12-30T10:00:02Z", "2026-12-30T10:00:06Z", "4s"},
		{"bad", "", "-"},
	} {
		status := client.JobRunStatus{StartTime: tc.start, EndTime: tc.end}
		if got := jobRunDuration(status, now); got != tc.want {
			t.Errorf("%v: got %q, want %q", status, got, tc.want)
		}
	}
}
