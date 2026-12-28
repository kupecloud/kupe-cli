package auth

import (
	"os"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/auth"
)

func TestMain(m *testing.M) {
	auth.UseMemoryKeyringForTest()
	os.Exit(m.Run())
}
