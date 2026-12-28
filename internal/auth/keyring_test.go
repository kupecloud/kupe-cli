package auth

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/zalando/go-keyring"
)

// blockedAtStart records, before TestMain swaps in the in-memory keyring,
// whether a test binary starts without the OS keyring.
var blockedAtStart bool

func TestMain(m *testing.M) {
	// Compared by address: calling it would delete a real entry if the guard
	// were missing.
	blockedAtStart = reflect.ValueOf(keyringDelete).Pointer() != reflect.ValueOf(keyring.Delete).Pointer()
	UseMemoryKeyringForTest()
	os.Exit(m.Run())
}

func TestTestBinaryStartsWithoutTheOSKeyring(t *testing.T) {
	if !blockedAtStart {
		t.Fatal("a test binary starts with the real OS keyring; want the guard installed by init")
	}
}

// A plaintext login deletes the context's keyring entry and ignores the
// error, so only a panic makes a test that reaches the OS keyring fail.
func TestBlockedKeyringFailsAPlaintextLogin(t *testing.T) {
	swapKeyringFns(t, nil, nil, nil)
	blockKeyring()
	m := newManagerWith(NewKeyringStorage(), NewPlaintextStorage(t.TempDir()+"/credentials.yaml"), "plaintext")

	defer func() {
		if got := recover(); got != keyringBlocked {
			t.Fatalf("recovered %v; want the keyring guard's panic", got)
		}
	}()
	_, _ = m.Set("acme", "kupe_test")
	t.Fatal("a plaintext login did not hit the keyring guard")
}

// swapKeyringFns temporarily replaces the low-level keyring function vars and
// returns a restore func. Lets us simulate raw backend errors (e.g. a D-Bus
// connect failure on a headless Linux box) without a real Secret Service.
func swapKeyringFns(t *testing.T, get func(string, string) (string, error), set func(string, string, string) error, del func(string, string) error) {
	t.Helper()
	origGet, origSet, origDel := keyringGet, keyringSet, keyringDelete
	keyringGet, keyringSet, keyringDelete = get, set, del
	t.Cleanup(func() { keyringGet, keyringSet, keyringDelete = origGet, origSet, origDel })
}

// errDBus stands in for the raw, untyped errors zalando/go-keyring surfaces
// from the Secret Service provider on Linux when no secret service is running
// — it is NOT keyring.ErrUnsupportedPlatform.
var errDBus = errors.New("dbus: couldn't determine address of session bus")

func TestRealKeyringSetClassifiesRawErrorAsUnavailable(t *testing.T) {
	swapKeyringFns(t,
		func(string, string) (string, error) { return "", errDBus },
		func(string, string, string) error { return errDBus },
		func(string, string) error { return errDBus },
	)
	err := realKeyring{}.Set("svc", "ctx", "tok")
	if !errors.Is(err, ErrKeyringUnavailable) {
		t.Fatalf("Set raw D-Bus error: want ErrKeyringUnavailable, got %v", err)
	}
	if !errors.Is(err, errDBus) {
		t.Fatalf("Set should preserve the underlying cause; got %v", err)
	}
}

func TestRealKeyringSetTooBigStillClassifiedAsTooSmall(t *testing.T) {
	swapKeyringFns(t,
		keyring.Get,
		func(string, string, string) error { return keyring.ErrSetDataTooBig },
		keyring.Delete,
	)
	if err := (realKeyring{}).Set("svc", "ctx", "tok"); !errors.Is(err, ErrKeyringTooSmall) {
		t.Fatalf("Set too-big: want ErrKeyringTooSmall, got %v", err)
	}
}

func TestRealKeyringGetClassifiesRawErrorAsUnavailable(t *testing.T) {
	swapKeyringFns(t,
		func(string, string) (string, error) { return "", errDBus },
		keyring.Set,
		keyring.Delete,
	)
	if _, err := (realKeyring{}).Get("svc", "ctx"); !errors.Is(err, ErrKeyringUnavailable) {
		t.Fatalf("Get raw D-Bus error: want ErrKeyringUnavailable, got %v", err)
	}
}

func TestRealKeyringGetNotFoundPreserved(t *testing.T) {
	swapKeyringFns(t,
		func(string, string) (string, error) { return "", keyring.ErrNotFound },
		keyring.Set,
		keyring.Delete,
	)
	if _, err := (realKeyring{}).Get("svc", "ctx"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get not-found: want ErrNotFound, got %v", err)
	}
}

// TestKeyringSetFallsBackThroughManager wires the real keyring (with a raw
// backend error) through the Manager's default policy and asserts the
// documented keyring→plaintext fallback fires — the headless-Linux scenario.
func TestKeyringSetFallsBackThroughManager(t *testing.T) {
	swapKeyringFns(t,
		func(string, string) (string, error) { return "", errDBus },
		func(string, string, string) error { return errDBus },
		func(string, string) error { return errDBus },
	)
	pt := newFakeStorage("plaintext")
	m := newManagerWith(NewKeyringStorage(), pt, "")
	ref, err := m.Set("prod", "tok")
	if err != nil {
		t.Fatalf("Set should fall back to plaintext on raw keyring error; got %v", err)
	}
	if ref != "plaintext" {
		t.Fatalf("ref = %q; want plaintext", ref)
	}
	if pt.tokens["prod"] != "tok" {
		t.Fatalf("plaintext did not receive fallback: %+v", pt.tokens)
	}
}
