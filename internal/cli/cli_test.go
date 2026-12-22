package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunWritesSample(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.txt")
	out := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(in, []byte("Simply add 42 (hex) and 10 (bin) and you will see the result is 68.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	code := Run([]string{in, out})
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}

	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want := "Simply add 66 and 2 and you will see the result is 68.\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunBadArgs(t *testing.T) {
	if code := Run(nil); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
}
