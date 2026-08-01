package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCutDefaultFieldTwo(t *testing.T) {
	input := "f0\tf1\tf2\tf3\tf4\n0\t1\t2\t3\t4\n5\t6\t7\t8\t9\n"
	want := "f1\n1\n6\n"

	var out bytes.Buffer
	if err := cut(strings.NewReader(input), &out, 2); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutOtherFields(t *testing.T) {
	input := "f0\tf1\tf2\tf3\tf4\n0\t1\t2\t3\t4\n"

	tests := []struct {
		name  string
		field int
		want  string
	}{
		{name: "field 1", field: 1, want: "f0\n0\n"},
		{name: "field 3", field: 3, want: "f2\n2\n"},
		{name: "field 5", field: 5, want: "f4\n4\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cut(strings.NewReader(input), &out, tt.field); err != nil {
				t.Fatalf("cut() error = %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("cut() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCutSkipsShortLines(t *testing.T) {
	input := "a\tb\tc\nonly-one\nz\n"
	want := "b\n"

	var out bytes.Buffer
	if err := cut(strings.NewReader(input), &out, 2); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutEmptyInput(t *testing.T) {
	var out bytes.Buffer
	if err := cut(strings.NewReader(""), &out, 2); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != "" {
		t.Errorf("cut() = %q, want empty output", got)
	}
}

func TestCLICutFieldTwoFromSampleTSV(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "aben-cut")

	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build error: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, "-f2", "test/sample.tsv")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut: %v", err)
	}

	want := "f1\n1\n6\n11\n16\n21\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f2 test/sample.tsv = %q, want %q", got, want)
	}
}
