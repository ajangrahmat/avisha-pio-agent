package intelligence

import (
	"sort"
	"strings"
	"unicode"
)

type Action string

const (
	Build   Action = "build"
	Upload  Action = "upload"
	Clean   Action = "clean"
	Devices Action = "devices"
	Test    Action = "test"
	Monitor Action = "monitor"
)

type Step struct { Action Action }
type Plan struct { Steps []Step; Confidence string }
type Result struct { Plan Plan; Recognized bool; Diagnostic bool; Message string }

var aliases = map[Action][]string{
	Build:   {"build", "buid", "buld", "compile", "kompilasi", "kompile", "buat firmware", "bikin firmware"},
	Upload:  {"upload", "uplod", "uplaod", "upoad", "flash", "flashing", "unggah", "upload firmware", "unggah firmware"},
	Clean:   {"clean", "cleen", "bersihkan", "bersihkan build", "hapus build"},
	Devices: {"devices", "device", "ports", "port", "lihat port", "cek port", "daftar perangkat", "serial devices"},
	Test:    {"test", "testing", "uji", "jalankan test", "jalankan tes"},
	Monitor: {"monitor", "monitr", "serial monitor", "buka serial", "serial", "pantau serial"},
}

func Normalize(input string) string {
	input = strings.ToLower(strings.TrimSpace(input))
	var b strings.Builder
	lastSpace := false
	for _, r := range input {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r); lastSpace = false
		} else if unicode.IsSpace(r) || unicode.IsPunct(r) {
			if !lastSpace { b.WriteByte(' '); lastSpace = true }
		}
	}
	return strings.TrimSpace(b.String())
}

func Parse(input string) Result {
	normalized := Normalize(input)
	if normalized == "" { return Result{Message: "Ketik perintah atau /help."} }
	if containsAny(normalized, "kenapa", "mengapa", "why", "gagal", "error", "masalah", "jelaskan", "explain") {
		return Result{Diagnostic: true, Message: "Permintaan diagnosis"}
	}
	parts := splitSequence(normalized)
	steps := make([]Step, 0, len(parts))
	for _, part := range parts {
		action, ok := matchAction(part)
		if !ok { return Result{Message: "Perintah belum dikenali secara lokal."} }
		steps = append(steps, Step{Action: action})
	}
	if len(steps) == 0 { return Result{Message: "Perintah belum dikenali secara lokal."} }
	confidence := "high"
	return Result{Recognized: true, Plan: Plan{Steps: steps, Confidence: confidence}}
}

func splitSequence(s string) []string {
	for _, sep := range []string{" kemudian ", " lalu ", " terus ", " dan kemudian ", " then ", " and then "} {
		s = strings.ReplaceAll(s, sep, "|")
	}
	raw := strings.Split(s, "|")
	out := make([]string, 0, len(raw))
	for _, p := range raw { if p = strings.TrimSpace(p); p != "" { out = append(out, p) } }
	return out
}

func matchAction(part string) (Action, bool) {
	// Exact aliases and phrases first.
	actions := make([]string, 0, len(aliases))
	for a := range aliases { actions = append(actions, string(a)) }
	sort.Strings(actions)
	for _, name := range actions {
		a := Action(name)
		for _, alias := range aliases[a] { if part == alias { return a, true } }
	}
	// Accept a command phrase surrounded by simple filler words.
	for a, words := range aliases {
		for _, alias := range words {
			if strings.Contains(part, alias) { return a, true }
		}
	}
	// Bounded typo correction only for a single command-like token.
	fields := strings.Fields(part)
	if len(fields) == 1 {
		best, bestDistance := Action(""), 3
		for a, words := range aliases {
			for _, alias := range words {
				if strings.Contains(alias, " ") { continue }
				d := levenshtein(fields[0], alias)
				if d < bestDistance { best, bestDistance = a, d }
			}
		}
		if bestDistance <= 1 { return best, true }
	}
	return "", false
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev { prev[j] = j }
	for i, ca := range ra {
		curr := make([]int, len(rb)+1); curr[0] = i+1
		for j, cb := range rb {
			cost := 0; if ca != cb { cost = 1 }
			curr[j+1] = min(curr[j]+1, prev[j+1]+1, prev[j]+cost)
		}
		prev = curr
	}
	return prev[len(rb)]
}

func containsAny(s string, values ...string) bool {
	for _, v := range values { if strings.Contains(s, v) { return true } }
	return false
}
