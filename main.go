package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	field := 2
	var filePath string

	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-f") {
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "-f"))
			if err != nil || n < 1 {
				fmt.Fprintf(os.Stderr, "aben-cut: invalid field specifier: %s\n", arg)
				os.Exit(1)
			}
			field = n
			continue
		}
		filePath = arg
	}

	if filePath == "" {
		fmt.Fprintln(os.Stderr, "usage: aben-cut -fN file")
		os.Exit(1)
	}

	f, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := cut(f, os.Stdout, field); err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
}

func cut(r io.Reader, w io.Writer, field int) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		if field <= len(fields) {
			if _, err := fmt.Fprintln(w, fields[field-1]); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
