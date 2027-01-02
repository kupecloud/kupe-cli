package job

import (
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestRuns_Empty(t *testing.T) {
	for _, format := range []string{"table", "json"} {
		out, stderr, err := run(factoryWith(t, clienttest.New()), "runs", "nightly-report", "-o", format)
		if err != nil || stderr != "Shows runs started through Kupe. Scheduled runs are on the job's page in the console.\n" ||
			(format == "table" && out != "") || (format == "json" && out != "[]\n") {
			t.Fatalf("%s: %q %q %v", format, out, stderr, err)
		}
	}
}

func TestRuns_Details(t *testing.T) {
	fake := clienttest.New()
	item := testRun("Succeeded")
	item.Input = "full\n"
	item.Status.Result = "42 rows"
	fake.JobRuns = []client.JobRun{*item}
	out, _, err := run(factoryWith(t, fake), "runs", "nightly-report", runID)
	if err != nil || !strings.Contains(out, `"full\n"`) || !strings.Contains(out, "42 rows") {
		t.Fatalf("detail = %q, err = %v", out, err)
	}
	_, _, err = run(factoryWith(t, fake), "runs", "other", runID)
	if cli.ExitCode(err) != 4 || err.Error() != `job run "run-0a1b2c3d4e5f6071" not found` {
		t.Fatalf("missing = %v", err)
	}
}
