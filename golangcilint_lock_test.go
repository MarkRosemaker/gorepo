//go:build unix

package gorepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/spf13/afero"
)

// TestGolangCILint_WaitsForAnother: golangci-lint holds a lock in the
// temporary directory while it runs, and by default gives up after five
// seconds of waiting for another to let go of it, failing with "parallel
// golangci-lint is running". A run over many repositories lints in one while
// it tests another whose tests lint, so it waits instead.
func TestGolangCILint_WaitsForAnother(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("golangci-lint not found in PATH")
	}

	// A temporary directory of the test's own, so the lock is no other golangci-lint's.
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	lock, err := os.OpenFile(filepath.Join(tmp, "golangci-lint.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()

	// Held as another golangci-lint holds it, for longer than the five seconds it waits by default.
	fd := int(lock.Fd())
	if err := syscall.Flock(fd, syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}

	released := make(chan struct{})
	defer func() { <-released }()

	go func() {
		defer close(released)

		time.Sleep(7 * time.Second)

		_ = syscall.Flock(fd, syscall.LOCK_UN)
	}()

	repo := newTestRepo(t)
	if err := afero.WriteFile(repo, "go.mod", []byte("module example.com/test\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	start := time.Now()

	if err := repo.GolangCILint(t.Context()); err != nil {
		t.Fatalf("gave up waiting for the other golangci-lint: %v", err)
	}

	if waited := time.Since(start); waited < 6*time.Second {
		t.Errorf("finished after %s, while the lock was held for 7s: it did not wait for it", waited)
	}
}
