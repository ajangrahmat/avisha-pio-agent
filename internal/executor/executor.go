package executor

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/ajangrahmat/avisha-pio-agent/internal/intelligence"
	"github.com/ajangrahmat/avisha-pio-agent/internal/platformio"
)

type Executor struct { PlatformIO platformio.Runner }

func (e Executor) Execute(ctx context.Context, plan intelligence.Plan, projectDir string, output io.Writer, confirm func(string) bool) error {
	for i, step := range plan.Steps {
		if step.Action == intelligence.Upload {
			if confirm == nil || !confirm("Upload akan mem-flash firmware ke perangkat. Lanjutkan? [y/N] ") {
				return fmt.Errorf("upload dibatalkan")
			}
		}
		fmt.Fprintf(output, "\n[%d/%d] %s...\n", i+1, len(plan.Steps), strings.ToUpper(string(step.Action)))
		if err := e.PlatformIO.Run(ctx, platformio.Action(step.Action), projectDir, output); err != nil {
			return fmt.Errorf("%s gagal; langkah berikutnya tidak dijalankan: %w", step.Action, err)
		}
		fmt.Fprintf(output, "\n[%s] selesai.\n", step.Action)
	}
	return nil
}
