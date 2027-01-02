package job

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
	"github.com/kupecloud/kupe-cli/internal/ux"
)

const maxRunInput = 4096

var validRunKey = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

func newRunCmd(f *cli.Factory) *cobra.Command {
	var input, file, key, output string
	var wait bool
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "run NAME",
		Short: "Start a job run",
		Long: `Start a run and print its ID. Use --wait to print the result when it finishes.
Anyone who can read runs can see the input and result. Keep secrets out of both.`,
		Args: cobra.ExactArgs(1),
		Example: `  kupe job run nightly-report --idempotency-key deploy-481
  kupe job run nightly-report --wait --input-file -`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("input") && cmd.Flags().Changed("input-file") {
				return cli.MisuseError("--input and --input-file cannot be used together")
			}
			if cmd.Flags().Changed("idempotency-key") && !validRunKey.MatchString(key) {
				return cli.MisuseError("--idempotency-key needs 1 to 128 letters, digits, dots, underscores or hyphens")
			}
			if timeout <= 0 {
				return cli.MisuseError("--wait-timeout must be positive")
			}
			format, err := printer.Resolve(f, output)
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			if cmd.Flags().Changed("input-file") {
				input, err = readRunInput(ctx, f.IOStreams.In, file)
				if err != nil {
					return err
				}
			}
			if len(input) > maxRunInput || !utf8.ValidString(input) || strings.ContainsRune(input, 0) {
				return cli.MisuseError("input must be UTF-8 text of at most 4096 bytes without NUL")
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			job := args[0]
			item, err := api.StartJobRun(ctx, job, client.StartJobRunRequest{Input: input}, key)
			if err != nil {
				return startRunError(err, job)
			}
			if wait {
				return waitForRun(ctx, f.IOStreams, api, job, item.ID, timeout, format)
			}
			if format.Kind == printer.Table {
				format.Kind = printer.Name
			}
			return printer.JobRun.One(f.IOStreams, format, item)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&input, "input", "", "Send up to 4096 bytes of UTF-8 text as KUPE_RUN_INPUT")
	flags.StringVar(&file, "input-file", "", "Read input from a file (- for stdin), including the last newline")
	flags.StringVar(&key, "idempotency-key", "", "Send the same key when a CI step is retried: the same run is returned instead of a second one. Kept for 24 hours or the job's newest 20 runs.")
	flags.BoolVar(&wait, "wait", false, "Wait for the run to finish")
	flags.DurationVar(&timeout, "wait-timeout", 65*time.Minute, "Stop waiting after this long. Raise it for longer jobs")
	flags.StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}

func readRunInput(ctx context.Context, in io.Reader, path string) (string, error) {
	if path != "-" {
		file, err := cli.OpenInputFile(ctx, path)
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", cli.Wrap(cli.ExitMisuse, "open input file", err)
		}
		defer func() { _ = file.Close() }()
		in = file
	}
	data, err := cli.ReadInput(ctx, in, maxRunInput+1)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", cli.Wrap(cli.ExitMisuse, "read run input", err)
	}
	return string(data), nil
}

func waitForRun(ctx context.Context, streams *cli.IOStreams, api client.Interface, job, id string, timeout time.Duration, format *printer.Format) error {
	label := "run " + id
	fmt.Fprintln(streams.ErrOut, label+" started")
	var final *client.JobRun
	poll := func(ctx context.Context) (string, bool, error) {
		item, err := api.GetJobRun(ctx, job, id)
		if err != nil {
			return "", false, err
		}
		switch item.Status.State {
		case "Succeeded", "Failed", "Cancelled":
			final = item
			return "", true, nil
		}
		return item.Status.State, false, nil
	}
	err := ux.WaitFor(ctx, streams, ux.WaitForOpts{
		Label: label, DoneVerb: "finished", Timeout: timeout,
		Poll: cmdutil.TolerateTransient(poll),
	})
	if err != nil {
		return waitRunError(err, job, id)
	}
	if err := printer.RenderOne(streams.Out, format, final, printer.JobRunOutcome(), printer.JobRun.Name); err != nil {
		return err
	}
	switch final.Status.State {
	case "Failed":
		return cli.New(cli.ExitGeneral, label+" failed")
	case "Cancelled":
		return cli.New(cli.ExitGeneral, label+" was cancelled")
	}
	return nil
}

func waitRunError(err error, job, id string) error {
	check := "kupe job runs " + job + " " + id
	switch {
	case errors.Is(err, ux.ErrWaitTimeout):
		return cli.TimeoutError("run " + id + " is still going").WithHint(check)
	case errors.Is(err, context.Canceled):
		return cli.New(cli.ExitInterrupted, "stopped waiting, run "+id+" is still going").
			WithHint("kupe job cancel " + job + " " + id)
	case cmdutil.IsTransientWaitErr(err):
		return runUnavailable("lost contact with the Kupe API while waiting", err).WithHint(check)
	}
	return runRequestError(err, job)
}

func startRunError(err error, job string) error {
	var setup *client.RequestNotSentError
	if cmdutil.IsTransientWaitErr(err) && !client.IsRateLimited(err) && !errors.As(err, &setup) {
		return runUnavailable("the run may have started", err).
			WithHint("check kupe job runs " + job + ", or use --idempotency-key so that a retry is safe")
	}
	return runRequestError(err, job)
}

func runRequestError(err error, job string) error {
	var setup *client.RequestNotSentError
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	case errors.As(err, &setup):
		if setup.TokenResolution {
			return cli.Wrap(cli.ExitAuth, "could not resolve credentials, request was not sent", cmdutil.SafeRequestCause(err))
		}
		return cli.Wrap(cli.ExitGeneral, "request was not sent", cmdutil.SafeRequestCause(err))
	case cmdutil.IsTransientWaitErr(err) && !client.IsRateLimited(err):
		return runUnavailable("could not reach the Kupe API", err)
	}
	switch client.ErrorCode(err) {
	case client.CodeJobInputNotAllowed:
		return cli.WrapAPI(cli.ExitMisuse, "this job does not accept input", err).WithHint("kupe job update " + job + " --allow-run-input")
	case client.CodeJobRunLimit:
		return cli.WrapAPI(cli.ExitRateLimited, "too many job runs", err).WithHint("kupe job runs " + job)
	case client.CodeJobRunKeyReused:
		return cli.WrapAPI(cli.ExitConflict, "this Idempotency-Key was already used with a different input", err)
	case client.CodeJobRunFinished:
		return cli.WrapAPI(cli.ExitConflict, "this run has already finished", err)
	}
	return cmdutil.TranslateCommon("job", job, err)
}

// Keep the cause for callers, but only expose the recovery message and the
// request ID. A failed request can include tenant input in its response.
type runFailure struct {
	message string
	cause   error
}

func (e *runFailure) Error() string {
	var api *client.APIError
	if errors.As(e.cause, &api) && api.RequestID != "" {
		return e.message + " (request-id: " + api.RequestID + ")"
	}
	return e.message
}

func (e *runFailure) Unwrap() error { return e.cause }

func runUnavailable(message string, err error) *cli.Error {
	return cli.Wrap(cli.ExitUnavailable, "", &runFailure{message: message, cause: err})
}
