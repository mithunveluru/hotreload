package runner

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "sync"
    "syscall"
    "time"
	"strings"

    "github.com/mithunveluru/hotreload/internal/logger"
)

type Runner struct {
    command             string
    GracefulStopTimeout time.Duration 

    mu       sync.Mutex
    cmd      *exec.Cmd
    doneCh   chan error 
    crashCh  chan error 
    stopping bool      
}

func NewRunner(command string) *Runner {
    return &Runner{
        command:             command,
        GracefulStopTimeout: 5 * time.Second,
    }
}
func buildCmd(command string) *exec.Cmd {
    parts := strings.Fields(command)
    if len(parts) == 1 {
        return exec.Command(parts[0])
    }
    
    if !strings.ContainsAny(command, "|&;<>()$`\\\"'") {
        return exec.Command(parts[0], parts[1:]...)
    }
    return exec.Command("sh", "-c", command)
}

func (r *Runner) Start() (<-chan error, error) {
    cmd := buildCmd(r.command)

    
    cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    if err := cmd.Start(); err != nil {
        return nil, fmt.Errorf("start process: %w", err)
    }

    doneCh := make(chan error, 1)
    crashCh := make(chan error, 1)

    r.mu.Lock()
    r.cmd = cmd
    r.doneCh = doneCh
    r.crashCh = crashCh
    r.stopping = false
    r.mu.Unlock()

    logger.Info("🚀 server started", "pid", cmd.Process.Pid)

    go func() {
        waitErr := cmd.Wait()
        doneCh <- waitErr

        r.mu.Lock()
        wasStopping := r.stopping
        r.mu.Unlock()

        if !wasStopping {
            
            select {
            case crashCh <- waitErr:
            default:
            }
        }
    }()

    return crashCh, nil
}

func (r *Runner) Stop() error {
    r.mu.Lock()
    if r.cmd == nil || r.cmd.Process == nil {
        r.mu.Unlock()
        return nil
    }
    r.stopping = true
    pid := r.cmd.Process.Pid
    doneCh := r.doneCh
    r.mu.Unlock()

    logger.Info("⏹  stopping server", "pid", pid)

    pgid := -pid 

    if err := syscall.Kill(pgid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
        logger.Warn("SIGTERM failed, will SIGKILL", "err", err)
    }

    select {
    case <-doneCh:
        logger.Info("server stopped gracefully")
    case <-time.After(r.GracefulStopTimeout):
        logger.Warn("graceful timeout elapsed, sending SIGKILL")
        _ = syscall.Kill(pgid, syscall.SIGKILL)
        <-doneCh 
        logger.Info("server killed")
    }

    r.mu.Lock()
    r.cmd = nil
    r.doneCh = nil
    r.crashCh = nil
    r.mu.Unlock()

    return nil
}
