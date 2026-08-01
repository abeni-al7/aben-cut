package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	fields := []int{2}
	delim := "\t"
	var filePath string

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "-f"):
			spec := strings.TrimPrefix(args[i], "-f")
			if spec == "" {
				if i+1 >= len(args) {
					fmt.Fprintln(os.Stderr, "aben-cut: option -f requires an argument")
					os.Exit(1)
				}
				i++
				spec = args[i]
			}
			parsed, err := parseFieldList(spec)
			if err != nil {
				fmt.Fprintf(os.Stderr, "aben-cut: invalid field specifier: %s\n", args[i])
				os.Exit(1)
			}
			fields = parsed
		case args[i] == "-d":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "aben-cut: option -d requires an argument")
				os.Exit(1)
			}
			i++
			delim = args[i]
		case strings.HasPrefix(args[i], "-d"):
			delim = strings.TrimPrefix(args[i], "-d")
		default:
			filePath = args[i]
		}
	}

	if utf8.RuneCountInString(delim) != 1 {
		fmt.Fprintf(os.Stderr, "aben-cut: invalid delimiter: %q\n", delim)
		os.Exit(1)
	}

	if filePath == "" {
		fmt.Fprintln(os.Stderr, "usage: aben-cut -fN[,M...] [-dX] file")
		os.Exit(1)
	}

	f, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := cut(f, os.Stdout, fields, delim); err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
}

func parseFieldList(spec string) ([]int, error) {
	parts := strings.FieldsFunc(spec, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty field list")
	}
	fields := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("invalid field: %q", p)
		}
		fields = append(fields, n)
	}
	return fields, nil
}

func cut(r io.Reader, w io.Writer, fields []int, delim string) error {
	scanner := bufio.NewScanner(r)
	firstLine := true
	for scanner.Scan() {
		line := scanner.Text()
		if firstLine {
			line = strings.TrimPrefix(line, "\ufeff")
			firstLine = false
		}
		split := strings.Split(line, delim)
		var selected []string
		for _, f := range fields {
			if f <= len(split) {
				selected = append(selected, split[f-1])
			}
		}
		if len(selected) > 0 {
			if _, err := fmt.Fprintln(w, strings.Join(selected, delim)); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}