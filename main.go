// Command github-actions-demo prints simple statistics for the numbers passed
// on the command line. It exists to give BrevFeed's Git & GitHub course a small,
// real Go project whose build, lint, and tests run in GitHub Actions.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run parses the arguments as numbers and prints their sum, mean, and max.
// It is separate from main so tests can exercise it without spawning a process.
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: github-actions-demo <number> [number...]")
	}

	values := make([]float64, 0, len(args))
	for _, a := range args {
		v, err := strconv.ParseFloat(a, 64)
		if err != nil {
			return fmt.Errorf("%q is not a number: %w", a, err)
		}
		values = append(values, v)
	}

	mean, err := Mean(values)
	if err != nil {
		return err
	}
	largest, err := Max(values)
	if err != nil {
		return err
	}

	fmt.Printf("count: %d\n", len(values))
	fmt.Printf("sum:   %g\n", Sum(values))
	fmt.Printf("mean:  %g\n", mean)
	fmt.Printf("max:   %g\n", largest)
	return nil
}
