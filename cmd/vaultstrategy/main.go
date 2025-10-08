// cmd/vaultstrategy/main.go
package main

import (
    "flag"
    "log"
    "os"

    "vaultstrategy/internal/vaultstrategy"
)

// Command line flags
var (
    verbose = flag.Bool("verbose", false, "Enable verbose logging")
    input   = flag.String("input", "", "Input file path")
    output  = flag.String("output", "", "Output file path")
)

func main() {
    // Parse command line flags
    flag.Parse()

    // Create and run the app
    app := vaultstrategy.NewApp(*verbose)
    if err := app.Run(*input, *output); err != nil {
        log.Printf("Error: %v", err)
        os.Exit(1)
    }
}