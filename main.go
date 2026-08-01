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
	field := 2
	delim := "\t"
	var filePath string

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "-f"):
			n, err := strconv.Atoi(strings.TrimPrefix(args[i], "-f"))
			if err != nil || n < 1 {
				fmt.Fprintf(os.Stderr, "aben-cut: invalid field specifier: %s\n", args[i])
				os.Exit(1)
			}
			field = n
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
		fmt.Fprintln(os.Stderr, "usage: aben-cut -fN [-dX] file")
		os.Exit(1)
	}

	f, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := cut(f, os.Stdout, field, delim); err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
}

func cut(r io.Reader, w io.Writer, field int, delim string) error {
	scanner := bufio.NewScanner(r)
	firstLine := true
	for scanner.Scan() {
		line := scanner.Text()
		if firstLine {
			line = strings.TrimPrefix(line, "\ufeff")
			firstLine = false
		}
		fields := strings.Split(line, delim)
		if field <= len(fields) {
			if _, err := fmt.Fprintln(w, fields[field-1]); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
