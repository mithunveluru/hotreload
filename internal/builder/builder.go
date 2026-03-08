package builder

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/mithunveluru/hotreload/internal/logger"
)

type Builder struct {
	Command string
}

func NewBuilder(command string) *Builder {
	return &Builder{Command: command}
}

func (b *Builder) Build(ctx context.Context) error {
	logger.Info("building", "cmd", b.Command)

	cmd := exec.CommandContext(ctx, "sh", "-c", b.Command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			logger.Warn("build cancelled — superseded by newer change")
			return fmt.Errorf("build cancelled: %w", ctx.Err())
		}
		logger.Error("build failed", "err", err)
		return fmt.Errorf("build failed: %w", err)
	}

	logger.Info("build succeeded")
	return nil
}
