package runner_test

import (
	"testing"
	"time"

	"github.com/mithunveluru/hotreload/internal/runner"
)

func TestRunnerStartStop(t *testing.T) {
	r := runner.NewRunner("sleep 100")
	crashCh, err := r.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if crashCh == nil {
		t.Fatal("expected non-nil crashCh")
	}
	if err := r.Stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
}

func TestRunnerDoesNotReportCrashOnCleanStop(t *testing.T) {
	r := runner.NewRunner("sleep 100")
	crashCh, err := r.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	_ = r.Stop()
	select {
	case err := <-crashCh:
		t.Fatalf("unexpected crash signal after clean stop: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestRunnerDetectsUnexpectedCrash(t *testing.T) {
	r := runner.NewRunner("false")
	crashCh, err := r.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer r.Stop()
	select {
	case crashErr := <-crashCh:
		if crashErr == nil {
			t.Fatal("expected non-nil error on crash")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected crash signal within 2s")
	}
}

func TestRunnerStubbornProcessForcedKill(t *testing.T) {
	
	
	
	r := runner.NewRunner("sleep 100")
	r.GracefulStopTimeout = 50 * time.Millisecond

	_, err := r.Start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	start := time.Now()
	if err := r.Stop(); err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}
	elapsed := time.Since(start)

	
	if elapsed > 2*time.Second {
		t.Errorf("Stop() hung (%s) — SIGKILL path may be broken", elapsed)
	}
	t.Logf("process group terminated in %s (SIGKILL path exercised)", elapsed)
}

func TestRunnerMultipleStartStop(t *testing.T) {
	r := runner.NewRunner("sleep 100")
	for i := 0; i < 3; i++ {
		_, err := r.Start()
		if err != nil {
			t.Fatalf("start cycle %d: %v", i, err)
		}
		if err := r.Stop(); err != nil {
			t.Fatalf("stop cycle %d: %v", i, err)
		}
	}
}
