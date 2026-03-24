package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"coinsmith/internal/builder"
	"coinsmith/internal/types"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <fixture.json>\n", os.Args[0])
		os.Exit(1)
	}

	fixtureFile := os.Args[1]

	// Read fixture
	fixtureData, err := os.ReadFile(fixtureFile)
	if err != nil {
		writeError("INVALID_FIXTURE", fmt.Sprintf("failed to read fixture file: %v", err), fixtureFile)
		os.Exit(1)
	}

	// Parse fixture
	var fixture types.Fixture
	if err := json.Unmarshal(fixtureData, &fixture); err != nil {
		writeError("INVALID_FIXTURE", fmt.Sprintf("failed to parse fixture JSON: %v", err), fixtureFile)
		os.Exit(1)
	}

	// Build transaction
	b, err := builder.NewBuilder(&fixture)
	if err != nil {
		writeError("INVALID_FIXTURE", err.Error(), fixtureFile)
		os.Exit(1)
	}

	result, err := b.Build()
	if err != nil {
		writeError("BUILD_FAILED", err.Error(), fixtureFile)
		os.Exit(1)
	}

	// Create report
	warnings := result.Warnings
	if warnings == nil {
		warnings = []types.Warning{}
	}

	report := types.Report{
		OK:             true,
		Network:        fixture.Network,
		Strategy:       "greedy",
		SelectedInputs: result.SelectedInputs,
		Outputs:        result.Outputs,
		ChangeIndex:    result.ChangeIndex,
		FeeSats:        result.FeeSats,
		FeeRateSatVB:   result.FeeRateSatVB,
		VBytes:         result.VBytes,
		RBFSignaling:   result.RBFSignaling,
		Locktime:       result.Locktime,
		LocktimeType:   result.LocktimeType,
		PSBTBase64:     result.PSBTBase64,
		Warnings:       warnings,
	}

	// Write output
	if err := writeOutput(&report, fixtureFile); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output: %v\n", err)
		os.Exit(1)
	}
}

func writeOutput(report *types.Report, fixtureFile string) error {
	// Create out directory if it doesn't exist
	if err := os.MkdirAll("out", 0755); err != nil {
		return fmt.Errorf("failed to create out directory: %w", err)
	}

	// Determine output file name
	baseName := filepath.Base(fixtureFile)
	outputFile := filepath.Join("out", baseName)

	// Marshal report
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	// Write to file
	if err := os.WriteFile(outputFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

func writeError(code, message, fixtureFile string) {
	report := types.Report{
		OK:       false,
		Warnings: []types.Warning{},
		Error: &types.ErrorInfo{
			Code:    code,
			Message: message,
		},
	}

	// Try to write error to output file
	if err := writeOutput(&report, fixtureFile); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write error output: %v\n", err)
	}

	// Also log to stderr
	fmt.Fprintf(os.Stderr, "Error %s: %s\n", code, message)
}
