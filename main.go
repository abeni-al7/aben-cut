package main

import (
	"bufio"
	"fmt"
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

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		if field <= len(fields) {
			fmt.Println(fields[field-1])
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "aben-cut: %v\n", err)
		os.Exit(1)
	}
}