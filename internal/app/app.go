package app

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ajangrahmat/avisha-pio-agent/internal/ai"
	"github.com/ajangrahmat/avisha-pio-agent/internal/executor"
	"github.com/ajangrahmat/avisha-pio-agent/internal/intelligence"
	"github.com/ajangrahmat/avisha-pio-agent/internal/platformio"
)

type App struct {
	AI ai.Client
	Executor executor.Executor
	In *bufio.Scanner
	Out *os.File
}

func New() *App {
	return &App{
		AI: ai.Client{BaseURL:os.Getenv("AVISHA_AI_BASE_URL"), APIKey:os.Getenv("AVISHA_AI_API_KEY"), Model:os.Getenv("AVISHA_AI_MODEL")},
		Executor: executor.Executor{PlatformIO:platformio.Runner{Executable:os.Getenv("AVISHA_PIO_EXECUTABLE")}},
		In: bufio.NewScanner(os.Stdin), Out:os.Stdout,
	}
}

func (a *App) Run(ctx context.Context) error {
	cwd, err := os.Getwd(); if err != nil { return err }
	fmt.Fprintln(a.Out, "AViSha PIO Agent — interactive development terminal")
	fmt.Fprintf(a.Out, "Project: %s\n", cwd)
	fmt.Fprintln(a.Out, "Ketik /help untuk bantuan, /exit untuk keluar.")
	for {
		fmt.Fprint(a.Out, "\n> ")
		if !a.In.Scan() { return a.In.Err() }
		input := strings.TrimSpace(a.In.Text())
		if input == "" { continue }
		switch input {
		case "/exit", "/quit": fmt.Fprintln(a.Out, "Sampai jumpa."); return nil
		case "/help": printHelp(a.Out); continue
		case "/version": fmt.Fprintln(a.Out, "AViSha PIO Agent 0.2.0-dev"); continue
		case "/pwd": fmt.Fprintln(a.Out, cwd); continue
		}
		if strings.HasPrefix(input, "/cd ") {
			target := strings.TrimSpace(strings.TrimPrefix(input, "/cd "))
			if !filepath.IsAbs(target) { target = filepath.Join(cwd, target) }
			info, statErr := os.Stat(target)
			if statErr != nil || !info.IsDir() { fmt.Fprintln(a.Out, "Folder tidak ditemukan."); continue }
			cwd, _ = filepath.Abs(target); fmt.Fprintf(a.Out, "Project directory: %s\n", cwd); continue
		}
		parsed := intelligence.Parse(input)
		if parsed.Recognized {
			err := a.Executor.Execute(ctx, parsed.Plan, cwd, a.Out, a.confirm)
			if err != nil { fmt.Fprintf(a.Out, "Error: %v\n", err) }
			continue
		}
		if a.AI.Configured() {
			fmt.Fprintln(a.Out, "[AI] Memproses pertanyaan...")
			answer, err := a.AI.Ask(ctx, input)
			if err != nil { fmt.Fprintf(a.Out, "AI error: %v\n", err) } else { fmt.Fprintln(a.Out, answer) }
		} else if parsed.Diagnostic {
			fmt.Fprintln(a.Out, "Permintaan ini membutuhkan diagnosis AI. Konfigurasikan AVISHA_AI_BASE_URL, AVISHA_AI_API_KEY, dan AVISHA_AI_MODEL.")
		} else {
			fmt.Fprintln(a.Out, "Perintah belum dikenali. Gunakan /help atau konfigurasi AI untuk pertanyaan teknis.")
		}
	}
}

func (a *App) confirm(prompt string) bool {
	fmt.Fprint(a.Out, prompt)
	if !a.In.Scan() { return false }
	answer := strings.ToLower(strings.TrimSpace(a.In.Text()))
	return answer == "y" || answer == "yes" || answer == "ya"
}

func printHelp(out *os.File) {
	fmt.Fprintln(out, "Perintah lokal (tanpa token AI):")
	fmt.Fprintln(out, "  build / compile / bikin firmware")
	fmt.Fprintln(out, "  upload / flash / unggah firmware")
	fmt.Fprintln(out, "  clean / bersihkan build")
	fmt.Fprintln(out, "  devices / lihat port")
	fmt.Fprintln(out, "  test / jalankan test")
	fmt.Fprintln(out, "  monitor / buka serial monitor")
	fmt.Fprintln(out, "  upload lalu buka serial monitor")
	fmt.Fprintln(out, "Perintah aplikasi: /cd <folder>, /pwd, /version, /help, /exit")
}
