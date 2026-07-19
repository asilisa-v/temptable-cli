// Command temptable prints a Celsius to Fahrenheit table with a
// configurable step.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/asilisa-v/temptable-cli/tempconv"
)

// run parses args, writes the table to out, and returns a process code.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(out)
	from := fs.Float64("from", 0, "first Celsius value")
	to := fs.Float64("to", 100, "last Celsius value")
	step := fs.Float64("step", 10, "gap between rows in degrees")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := tempconv.ValidateRange(*from, *to, *step); err != nil {
		fmt.Fprintf(out, "temptable: %v\n", err)
		return 2
	}
	fmt.Fprintln(out, tempconv.Header())
	for _, row := range tempconv.Rows(*from, *to, *step) {
		fmt.Fprintln(out, tempconv.FormatRow(row))
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
