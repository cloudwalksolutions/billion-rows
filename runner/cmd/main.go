package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"billion-rows-runner/pkg/config"
	"billion-rows-runner/pkg/executor"
	"billion-rows-runner/pkg/filesystem"
	"billion-rows-runner/src/benchmark"
	"billion-rows-runner/src/deviation"
	"billion-rows-runner/src/output"
	"billion-rows-runner/src/validation"
)

var cfg config.Config

var rootCmd = &cobra.Command{
	Use:   "runner",
	Short: "Billion Rows Challenge benchmark runner",
	Long: `A comprehensive benchmark runner for the Billion Rows Challenge that discovers,
runs, validates, and analyzes performance of different language implementations.

The runner automatically discovers language implementations by looking for directories
with Makefiles, runs benchmarks, validates output format, and provides detailed
performance analysis including deviation detection.`,
	RunE: runBenchmark,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Initialize config with defaults
	cfg = config.DefaultConfig()

	// Define flags
	rootCmd.Flags().StringVarP(&cfg.BaseDir, "dir", "d", cfg.BaseDir, "Base directory to search for implementations")
	rootCmd.Flags().StringSliceVarP(&cfg.FilterDirs, "filter", "f", cfg.FilterDirs, "Directories to filter out (comma-separated)")
	rootCmd.Flags().StringSliceVarP(&cfg.InputSizes, "sizes", "s", cfg.InputSizes, "Input sizes to benchmark (comma-separated)")
	rootCmd.Flags().BoolVarP(&cfg.Verbose, "verbose", "v", cfg.Verbose, "Verbose output")
	rootCmd.Flags().BoolVar(&cfg.Validate, "validate", cfg.Validate, "Validate output format and content")
	rootCmd.Flags().Float64Var(&cfg.DeviationThreshold, "deviation", cfg.DeviationThreshold, "Deviation threshold percentage for performance alerts")
	rootCmd.Flags().StringVar(&cfg.HistoryFile, "history", cfg.HistoryFile, "File to store historical results")
	rootCmd.Flags().StringVarP(&cfg.OutputFile, "output", "o", cfg.OutputFile, "Output file for results (JSON)")

	// Input command
	var inputCmd = &cobra.Command{
		Use:   "input [size]",
		Short: "Run benchmark for a specific input size",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSingleInput(args[0])
		},
	}

	// All command
	var allCmd = &cobra.Command{
		Use:   "all",
		Short: "Run benchmarks for all configured input sizes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAllInputs()
		},
	}

	rootCmd.AddCommand(inputCmd, allCmd)
}

func runBenchmark(cmd *cobra.Command, args []string) error {
	// If no subcommand is provided, run with default input
	if len(args) == 0 {
		return runAllInputs()
	}
	return runSingleInput(args[0])
}

func runSingleInput(input string) error {
	// Create services
	fs := filesystem.Real{}
	executor := executor.Real{}
	validator := validation.NewService()
	deviationSvc := deviation.NewService(cfg.DeviationThreshold)
	historySvc := deviation.NewHistoryService(cfg.HistoryFile, cfg.DeviationThreshold)
	outputSvc := output.NewService()
	printerSvc := output.NewPrinterService()

	// Create implementation and execution services
	implSvc := benchmark.NewImplementationService(fs, cfg.BaseDir, cfg.FilterDirs)
	execSvc := benchmark.NewExecutionService(executor, validator, cfg.BaseDir, cfg.Verbose, cfg.Validate)

	// Create benchmark service
	benchmarkSvc := benchmark.NewService(cfg, implSvc, execSvc, deviationSvc, historySvc)

	// Run single benchmark with history analysis
	result, err := benchmarkSvc.RunSingleWithHistory(input)
	if err != nil {
		return fmt.Errorf("benchmark failed: %w", err)
	}

	// Print results
	printerSvc.PrintResult(result)

	// Save results if output file is specified
	if cfg.OutputFile != "" {
		if err := outputSvc.SaveResult(result, cfg.OutputFile); err != nil {
			return fmt.Errorf("failed to save results: %w", err)
		}
	}

	return nil
}

func runAllInputs() error {
	// Create services
	fs := filesystem.Real{}
	executor := executor.Real{}
	validator := validation.NewService()
	deviationSvc := deviation.NewService(cfg.DeviationThreshold)
	historySvc := deviation.NewHistoryService(cfg.HistoryFile, cfg.DeviationThreshold)
	outputSvc := output.NewService()
	printerSvc := output.NewPrinterService()

	// Create implementation and execution services
	implSvc := benchmark.NewImplementationService(fs, cfg.BaseDir, cfg.FilterDirs)
	execSvc := benchmark.NewExecutionService(executor, validator, cfg.BaseDir, cfg.Verbose, cfg.Validate)

	// Create benchmark service
	benchmarkSvc := benchmark.NewService(cfg, implSvc, execSvc, deviationSvc, historySvc)

	// Run all benchmarks
	allResults, err := benchmarkSvc.RunAll()
	if err != nil {
		return fmt.Errorf("benchmark failed: %w", err)
	}

	// Print comprehensive results
	printerSvc.PrintAllResults(allResults)

	// Save results if output file is specified
	if cfg.OutputFile != "" {
		filename := cfg.OutputFile
		if !strings.HasSuffix(filename, ".json") {
			filename = strings.TrimSuffix(filename, ".json") + "_all.json"
		}
		if err := outputSvc.SaveAllResults(allResults, filename); err != nil {
			return fmt.Errorf("failed to save results: %w", err)
		}
	}

	return nil
}
