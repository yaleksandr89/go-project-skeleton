package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/yaleksandr89/go-project-skeleton/example"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, "Usage: repeat <value> <count>")
		return 1
	}

	count, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Fprintln(stderr, "Error: count must be an integer")
		return 1
	}

	result, err := example.Repeat(args[0], count)
	if err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 1
	}

	if _, err := fmt.Fprintln(stdout, result); err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
