package runname

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

const codeInUse = "run_name_in_use"

type refusalMessage struct {
	text  string
	cause error
}

func (e *refusalMessage) Error() string { return e.text }
func (e *refusalMessage) Unwrap() error { return e.cause }

func translateErr(err error) error {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		return err
	}

	code := client.ErrorCode(err)
	exit := cli.ExitCode(err)
	switch code {
	case "run_name_taken", "run_name_held", codeInUse, "run_name_cluster_unavailable",
		"run_name_released", "run_name_release_limit", "run_name_reserved", client.CodePlanLimitReached:
		exit = cli.ExitConflict
	case "run_name_invalid":
		exit = cli.ExitMisuse
	case client.CodeTenantSuspended, client.CodeTenantTerminating, client.CodePaymentSetupRequired, "run_name_busy":
		// Keep the HTTP status exit code.
	default:
		return err
	}

	message := apiErr.Message
	if strings.TrimSpace(message) == "" {
		message = apiErr.Error()
	}
	if code == codeInUse {
		var body struct {
			UsedBy []client.RunNameUse `json:"usedBy"`
		}
		if json.Unmarshal(apiErr.Body(), &body) == nil {
			lines := []string{message}
			for _, use := range body.UsedBy {
				lines = append(lines, "  "+printer.RunNameUseText(use))
			}
			message = strings.Join(lines, "\n")
		}
	}
	return cli.Wrap(exit, "", &refusalMessage{text: message, cause: err})
}
