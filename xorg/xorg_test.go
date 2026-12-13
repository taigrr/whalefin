package xorg

import (
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestStopXRejectsInvalidPID(t *testing.T) {
	err := StopX(0)
	if !errors.Is(err, ErrInvalidPID) {
		t.Fatalf("got %v, want ErrInvalidPID", err)
	}
}

func TestStopXReturnsFindProcessError(t *testing.T) {
	wantErr := errors.New("lookup failed")
	originalFindProcess := findProcess
	findProcess = func(pid int) (*os.Process, error) {
		if pid != 1234 {
			t.Fatalf("got pid %d, want 1234", pid)
		}
		return nil, wantErr
	}
	defer func() {
		findProcess = originalFindProcess
	}()

	err := StopX(1234)
	if !errors.Is(err, wantErr) {
		t.Fatalf("got %v, want %v", err, wantErr)
	}
}

// Run a disposable child instead of touching the display manager's X server.
func TestStopXProcessHelper(t *testing.T) {
	if os.Getenv("WHALEFIN_TEST_X_PROCESS") != "1" {
		return
	}
	time.Sleep(time.Hour)
}

func TestStopXTerminatesProcess(t *testing.T) {
	command := exec.Command(os.Args[0], "-test.run=^TestStopXProcessHelper$")
	command.Env = append(os.Environ(), "WHALEFIN_TEST_X_PROCESS=1")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- command.Wait() }()
	waited := false
	t.Cleanup(func() {
		_ = command.Process.Kill()
		if !waited {
			<-finished
		}
	})
	if err := StopX(command.Process.Pid); err != nil {
		t.Fatalf("StopX: %v", err)
	}
	select {
	case err := <-finished:
		waited = true
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			t.Fatalf("expected killed child, got %v", err)
		}
		if command.ProcessState.Success() {
			t.Fatal("child exited successfully instead of being killed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("StopX did not terminate the child")
	}
}

func TestStopXReturnsKillError(t *testing.T) {
	command := exec.Command(os.Args[0], "-test.run=^TestStopXProcessHelper$")
	if err := command.Run(); err != nil {
		t.Fatal(err)
	}
	originalFindProcess := findProcess
	findProcess = func(pid int) (*os.Process, error) {
		return command.Process, nil
	}
	t.Cleanup(func() { findProcess = originalFindProcess })
	if err := StopX(os.Getpid()); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("got %v, want wrapped os.ErrProcessDone", err)
	}
}

func TestStopXInvalidPIDSkipsLookup(t *testing.T) {
	originalFindProcess := findProcess
	findProcess = func(pid int) (*os.Process, error) {
		t.Fatalf("looked up invalid pid %d", pid)
		return nil, nil
	}
	t.Cleanup(func() { findProcess = originalFindProcess })
	for _, pid := range []int{0, -1, -42} {
		if err := StopX(pid); !errors.Is(err, ErrInvalidPID) {
			t.Errorf("StopX(%d) = %v, want ErrInvalidPID", pid, err)
		}
	}
}
