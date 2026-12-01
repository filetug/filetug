package profiling

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDoMemProfiling(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test with goroutines in short mode")
	}
	if runMemProfilingFixtureInChild(t) {
		return
	}
	// The child owns these globals until process exit; endless workers cannot
	// race with restoration or another test's overrides.

	memProfilingInterval = 100 * time.Millisecond

	// Test success case
	dir := t.TempDir()
	tempFile := filepath.Join(dir, "mem.prof")
	defer func() {
		_ = os.Remove(tempFile)
	}()

	osCreate = os.Create
	// Use the real default heap writer in this isolated child.

	writeMemProfile := DoMemProfiling(tempFile)
	if writeMemProfile == nil {
		t.Fatal("expected writeMemProfile to be not nil")
	}

	// Manually trigger once
	writeMemProfile()

	if _, err := os.Stat(tempFile); os.IsNotExist(err) {
		t.Errorf("expected profile file to be created")
	}

	// Wait for goroutine to run at least once
	time.Sleep(300 * time.Millisecond)
}

func TestDoMemProfiling_ErrorOsCreate(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test with goroutines in short mode")
	}
	if runMemProfilingFixtureInChild(t) {
		return
	}
	// The child owns these globals until process exit; endless workers cannot
	// race with restoration or another test's overrides.

	memProfilingInterval = 100 * time.Millisecond
	osCreate = func(name string) (*os.File, error) {
		return nil, errors.New("mock error")
	}
	// Use the real default heap writer in this isolated child.

	profilePath := filepath.Join(t.TempDir(), "invalid")
	writeMemProfile := DoMemProfiling(profilePath)
	writeMemProfile()
	time.Sleep(300 * time.Millisecond)
}

func TestDoMemProfiling_ErrorPprofWriteHeapProfile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test with goroutines in short mode")
	}
	if runMemProfilingFixtureInChild(t) {
		return
	}
	// The child owns these globals until process exit; endless workers cannot
	// race with restoration or another test's overrides.

	memProfilingInterval = 100 * time.Millisecond
	tempFile := filepath.Join(t.TempDir(), "mem_err.prof")

	osCreate = os.Create
	pprofWriteHeapProfile = func(w io.Writer) error {
		return errors.New("mock pprof error")
	}

	writeMemProfile := DoMemProfiling(tempFile)
	writeMemProfile()
	time.Sleep(300 * time.Millisecond)
}

// DoMemProfiling intentionally has no stop API. Process isolation retains its
// real worker assertions without changing production or leaking workers/files.
func runMemProfilingFixtureInChild(t *testing.T) bool {
	t.Helper()
	name := t.Name()
	if os.Getenv("FILETUG_PROFILE_TEST_CHILD") == name {
		return false
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	args := []string{"-test.run=^" + name + "$", "-test.timeout=5s"}
	// Preserve coverage from the real instrumented child in go test's owned dir.
	if coverage := flag.Lookup("test.gocoverdir"); coverage != nil {
		if dir := coverage.Value.String(); dir != "" {
			args = append(args, "-test.gocoverdir="+dir)
		}
	}
	command := exec.CommandContext(ctx, os.Args[0], args...)
	dir := t.TempDir()
	command.Dir = dir
	command.Env = append(os.Environ(), "FILETUG_PROFILE_TEST_CHILD="+name, "TMPDIR="+dir)
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated profiler fixture failed: %v\n%s", err, out)
	}
	return true
}
