package main

import (
	"fmt"
	"os"

	"github.com/h0psc0tch/martianrobots/internal/application"
	"github.com/spf13/afero"
)

func main() {
	fs := afero.NewOsFs()
	err := application.Run(fs, os.Stdout, os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: martianrobots <input_file>")
	fmt.Println("  <input_file>: Path to the input file containing the map and robot instructions.")
}
