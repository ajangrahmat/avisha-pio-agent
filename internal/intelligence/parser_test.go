package intelligence

import "testing"

func TestParseCommands(t *testing.T) {
	cases := []struct{ input string; want Action }{
		{"build", Build}, {"buld", Build}, {"buid", Build},
		{"unggah firmware", Upload}, {"uplod", Upload},
		{"bersihkan build", Clean}, {"lihat port", Devices},
		{"buka serial monitor", Monitor}, {"jalankan test", Test},
	}
	for _, tc := range cases {
		got := Parse(tc.input)
		if !got.Recognized || len(got.Plan.Steps) != 1 || got.Plan.Steps[0].Action != tc.want {
			t.Errorf("Parse(%q) = %#v, want %s", tc.input, got, tc.want)
		}
	}
}

func TestParseSequence(t *testing.T) {
	got := Parse("upload terus buka serial monitor")
	if !got.Recognized || len(got.Plan.Steps) != 2 || got.Plan.Steps[0].Action != Upload || got.Plan.Steps[1].Action != Monitor {
		t.Fatalf("unexpected sequence: %#v", got)
	}
}

func TestDiagnosticIsNotUpload(t *testing.T) {
	got := Parse("kenapa upload saya gagal?")
	if got.Recognized || !got.Diagnostic { t.Fatalf("diagnostic misclassified: %#v", got) }
}
