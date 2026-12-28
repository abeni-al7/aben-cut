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
	if err := cut(strings.NewReader(input), &out, []int{2}, "\t"); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutOtherFields(t *testing.T) {
	input := "f0\tf1\tf2\tf3\tf4\n0\t1\t2\t3\t4\n"

	tests := []struct {
		name   string
		fields []int
		want   string
	}{
		{name: "field 1", fields: []int{1}, want: "f0\n0\n"},
		{name: "field 3", fields: []int{3}, want: "f2\n2\n"},
		{name: "field 5", fields: []int{5}, want: "f4\n4\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cut(strings.NewReader(input), &out, tt.fields, "\t"); err != nil {
				t.Fatalf("cut() error = %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("cut() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCutPrintsEmptyLineForShortLines(t *testing.T) {
	input := "a\tb\tc\nonly-one\n\nd\te\tf\nz\n"
	want := "b\n\n\ne\n\n"

	var out bytes.Buffer
	if err := cut(strings.NewReader(input), &out, []int{2}, "\t"); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutEmptyInput(t *testing.T) {
	var out bytes.Buffer
	if err := cut(strings.NewReader(""), &out, []int{2}, "\t"); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != "" {
		t.Errorf("cut() = %q, want empty output", got)
	}
}

func TestCutCustomDelimiter(t *testing.T) {
	input := "Song title,Artist,Year\n\"10000 Reasons (Bless the Lord)\",Matt Redman,2012\n\"Africa\",Toto,1982\n"
	want := "Song title\n\"10000 Reasons (Bless the Lord)\"\n\"Africa\"\n"

	var out bytes.Buffer
	if err := cut(strings.NewReader(input), &out, []int{1}, ","); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutMultipleFields(t *testing.T) {
	input := "f0\tf1\tf2\tf3\tf4\n0\t1\t2\t3\t4\n5\t6\t7\t8\t9\n"
	want := "f0\tf1\n0\t1\n5\t6\n"

	var out bytes.Buffer
	if err := cut(strings.NewReader(input), &out, []int{1, 2}, "\t"); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutMultipleFieldsCustomDelimiter(t *testing.T) {
	input := "Song title,Artist,Year\n\"10000 Reasons (Bless the Lord)\",Matt Redman,2012\n\"Africa\",Toto,1982\n"
	want := "Song title,Artist\n\"10000 Reasons (Bless the Lord)\",Matt Redman\n\"Africa\",Toto\n"

	var out bytes.Buffer
	if err := cut(strings.NewReader(input), &out, []int{1, 2}, ","); err != nil {
		t.Fatalf("cut() error = %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("cut() = %q, want %q", got, want)
	}
}

func TestCutMultipleFieldsShortLines(t *testing.T) {
	input := "a\tb\tc\nonly-one\nd\te\n"

	tests := []struct {
		name   string
		fields []int
		want   string
	}{
		{name: "some fields present", fields: []int{1, 2}, want: "a\tb\nonly-one\nd\te\n"},
		{name: "no fields present", fields: []int{2, 3}, want: "b\tc\n\ne\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cut(strings.NewReader(input), &out, tt.fields, "\t"); err != nil {
				t.Fatalf("cut() error = %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("cut() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseFieldList(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		want    []int
		wantErr bool
	}{
		{name: "single", spec: "1", want: []int{1}},
		{name: "comma separated", spec: "1,2", want: []int{1, 2}},
		{name: "whitespace separated", spec: "1 2", want: []int{1, 2}},
		{name: "mixed separators", spec: "1, 2 3", want: []int{1, 2, 3}},
		{name: "tab separated", spec: "1\t2", want: []int{1, 2}},
		{name: "empty", spec: "", wantErr: true},
		{name: "zero", spec: "0", wantErr: true},
		{name: "negative", spec: "-1", wantErr: true},
		{name: "non-numeric", spec: "abc", wantErr: true},
		{name: "mixed valid and invalid", spec: "1,abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFieldList(tt.spec)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseFieldList(%q) = %v, want error", tt.spec, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseFieldList(%q) error = %v", tt.spec, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("parseFieldList(%q) = %v, want %v", tt.spec, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("parseFieldList(%q) = %v, want %v", tt.spec, got, tt.want)
				}
			}
		})
	}
}

func buildBinary(t *testing.T, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "aben-cut")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build error: %v\n%s", err, out)
	}
	return bin
}

func TestCLICutFieldTwoFromSampleTSV(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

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

func TestCLICutWithCommaDelimiterAndHead(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command("bash", "-c", bin+" -f1 -d, test/fourchords.csv | head -n5")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -f1 -d, test/fourchords.csv | head -n5: %v", err)
	}

	want := "Song title\n\"10000 Reasons (Bless the Lord)\"\n\"20 Good Reasons\"\n\"Adore You\"\n\"Africa\"\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f1 -d, test/fourchords.csv | head -n5 = %q, want %q", got, want)
	}
}

func TestCLICutDefaultsToTab(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command(bin, "-f1", "test/sample.tsv")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -f1 test/sample.tsv: %v", err)
	}

	want := "f0\n0\n5\n10\n15\n20\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f1 test/sample.tsv = %q, want %q", got, want)
	}
}

func TestCLICutSeparateDelimiterArgument(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command("bash", "-c", bin+" -f1 -d , test/fourchords.csv | head -n5")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -f1 -d , test/fourchords.csv | head -n5: %v", err)
	}

	want := "Song title\n\"10000 Reasons (Bless the Lord)\"\n\"20 Good Reasons\"\n\"Adore You\"\n\"Africa\"\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f1 -d , test/fourchords.csv = %q, want %q", got, want)
	}
}

func TestCLICutInvalidDelimiter(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command(bin, "-f1", "-dab", "test/sample.tsv")
	err := cmd.Run()
	if err == nil {
		t.Fatal("aben-cut -f1 -dab test/sample.tsv: expected error, got nil")
	}
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		t.Errorf("aben-cut -f1 -dab test/sample.tsv: exit code = %v, want 1", err)
	}
}

func TestCLICutMultipleFieldsFromSampleTSV(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command(bin, "-f1,2", "test/sample.tsv")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -f1,2 test/sample.tsv: %v", err)
	}

	want := "f0\tf1\n0\t1\n5\t6\n10\t11\n15\t16\n20\t21\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f1,2 test/sample.tsv = %q, want %q", got, want)
	}
}

func TestCLICutMultipleFieldsWhitespaceSeparated(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command("bash", "-c", bin+" -d, -f\"1 2\" test/fourchords.csv | head -n5")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -d, -f\"1 2\" test/fourchords.csv | head -n5: %v", err)
	}

	want := "Song title,Artist\n\"10000 Reasons (Bless the Lord)\",Matt Redman\u00a0and\u00a0Jonas Myrin\n\"20 Good Reasons\",Thirsty Merc\n\"Adore You\",Harry Styles\n\"Africa\",Toto\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -d, -f\"1 2\" test/fourchords.csv | head -n5 = %q, want %q", got, want)
	}
}

func TestCLICutNoFileReadsFromStdin(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command(bin, "-f2")
	cmd.Stdin = strings.NewReader("f0\tf1\tf2\n0\t1\t2\n5\t6\t7\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -f2 with stdin: %v", err)
	}

	want := "f1\n1\n6\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f2 with stdin = %q, want %q", got, want)
	}
}

func TestCLICutDashReadsFromStdin(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command(bin, "-f2", "-")
	cmd.Stdin = strings.NewReader("f0\tf1\tf2\n0\t1\t2\n5\t6\t7\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running aben-cut -f2 - with stdin: %v", err)
	}

	want := "f1\n1\n6\n"
	if got := string(out); got != want {
		t.Errorf("aben-cut -f2 - with stdin = %q, want %q", got, want)
	}
}

func TestCLICutTailFromStdin(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command("bash", "-c", "tail -n5 test/fourchords.csv | "+bin+" -d, -f\"1 2\"")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running tail -n5 test/fourchords.csv | aben-cut -d, -f\"1 2\": %v", err)
	}

	want := "\"Young Volcanoes\",Fall Out Boy\n\"You Found Me\",The Fray\n\"You'll Think Of Me\",Keith Urban\n\"You're Not Sorry\",Taylor Swift\n\"Zombie\",The Cranberries\n"
	if got := string(out); got != want {
		t.Errorf("tail -n5 test/fourchords.csv | aben-cut -d, -f\"1 2\" = %q, want %q", got, want)
	}
}

func TestCLICutInvalidFieldList(t *testing.T) {
	bin := buildBinary(t, t.TempDir())

	cmd := exec.Command(bin, "-f1,abc", "test/sample.tsv")
	err := cmd.Run()
	if err == nil {
		t.Fatal("aben-cut -f1,abc test/sample.tsv: expected error, got nil")
	}
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		t.Errorf("aben-cut -f1,abc test/sample.tsv: exit code = %v, want 1", err)
	}
}
