package builder_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mithunveluru/hotreload/internal/builder"
)

func TestBuilderSuccessfulBuild(t *testing.T) {
	b := builder.NewBuilder("echo 'build ok'")
	if err := b.Build(context.Background()); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
}

func TestBuilderFailedBuild(t *testing.T) {
	b := builder.NewBuilder("exit 1")
	if err := b.Build(context.Background()); err == nil {
		t.Fatal("expected error from failing build command")
	}
}

func TestBuilderContextCancellation(t *testing.T) {
	b := builder.NewBuilder("sleep 30")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- b.Build(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("build did not cancel in time")
	}
}
