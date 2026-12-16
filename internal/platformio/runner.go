package platformio

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type Action string

const (
	Build Action = "build"
	Upload Action = "upload"
	Clean Action = "clean"
	Devices Action = "devices"
	Test Action = "test"
	Monitor Action = "monitor"
)

type Runner struct { Executable string }

func (r Runner) Run(ctx context.Context, action Action, projectDir string, output io.Writer) error {
	executable := strings.TrimSpace(r.Executable)
	if executable == "" { executable = "pio" }
	if _, err := exec.LookPath(executable); err != nil {
		return fmt.Errorf("PlatformIO CLI tidak ditemukan (%s). Install PlatformIO Core atau atur AVISHA_PIO_EXECUTABLE", executable)
	}
	args := arguments(action)
	if args == nil { return fmt.Errorf("aksi PlatformIO tidak dikenal: %s", action) }
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = projectDir
	cmd.Stdout = output
	cmd.Stderr = output
	cmd.Env = os.Environ()
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil { return ctx.Err() }
		if exitErr, ok := err.(*exec.ExitError); ok { return fmt.Errorf("PlatformIO selesai dengan exit code %d", exitErr.ExitCode()) }
		return fmt.Errorf("gagal menjalankan PlatformIO: %w", err)
	}
	return nil
}

func arguments(action Action) []string {
	switch action {
	case Build: return []string{"run"}
	case Upload: return []string{"run", "--target", "upload"}
	case Clean: return []string{"run", "--target", "clean"}
	case Devices: return []string{"device", "list"}
	case Test: return []string{"test"}
	case Monitor: return []string{"device", "monitor"}
	default: return nil
	}
}
