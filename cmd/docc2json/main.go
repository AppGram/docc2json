package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/AppGram/docc2json/internal/filter"
	"github.com/AppGram/docc2json/internal/models/config"
	"github.com/AppGram/docc2json/internal/parser"
	"github.com/AppGram/docc2json/internal/transformer"
	"github.com/AppGram/docc2json/internal/ui"
	"github.com/AppGram/docc2json/internal/writer"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var (
	inputPath            string
	outputPath           string
	publicOnly           bool
	moduleName           string
	verbose              bool
	compact              bool
	filterProtocols      string
	keepAllConformances  bool
	groupByPrefix        bool
	includeArticles      bool
	groupConfigPath      string
)

const version = "1.0.0"

func main() {
	rootCmd := &cobra.Command{
		Use:   "docc2json",
		Short: "Convert DocC documentation to JSON",
		Long: `A Go CLI tool that parses Apple's DocC JSON documentation output
and converts it to a clean, structured JSON schema suitable for web documentation sites and SDKs.`,
		Version: version,
		RunE:    run,
	}

	rootCmd.Flags().StringVarP(&inputPath, "input", "i", "", "Path to .doccarchive or docs/data folder (required)")
	rootCmd.Flags().StringVarP(&outputPath, "output", "o", "output.json", "Output JSON file path")
	rootCmd.Flags().BoolVarP(&publicOnly, "public-only", "p", false, "Include only public API symbols")
	rootCmd.Flags().StringVarP(&moduleName, "module", "m", "", "Module name (auto-detect if not provided)")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose logging")
	rootCmd.Flags().BoolVar(&compact, "compact", false, "Output compact JSON (no indentation)")
	rootCmd.Flags().StringVar(&filterProtocols, "filter-protocols", "", "Comma-separated list of additional protocol names to filter out (e.g., \"MyProtocol,AnotherProtocol\")")
	rootCmd.Flags().BoolVar(&keepAllConformances, "keep-all-conformances", false, "Keep all protocol conformances without filtering (for debugging)")
	rootCmd.Flags().BoolVar(&groupByPrefix, "group-by-prefix", false, "Group types by name prefix (e.g., SurveyMap, SurveyData -> Survey group)")
	rootCmd.Flags().StringVar(&groupConfigPath, "group-config", "", "Path to YAML file with custom grouping configuration (requires --group-by-prefix)")
	rootCmd.Flags().BoolVar(&includeArticles, "include-articles", false, "Include documentation articles and tutorials")

	rootCmd.MarkFlagRequired("input")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	// Setup logger
	logger := setupLogger(verbose)
	defer logger.Sync()

	logger.Info("starting docc2json conversion",
		zap.String("input", inputPath),
		zap.String("output", outputPath),
		zap.Bool("publicOnly", publicOnly),
		zap.String("module", moduleName),
	)

	// Step 1: Walk DocC files
	spinner := ui.NewSpinner("Scanning DocC files...")
	spinner.Start()

	logger.Info("scanning DocC files...")
	fileWalker, err := parser.NewFileWalker(inputPath, moduleName)
	if err != nil {
		spinner.Fail("Failed to create file walker")
		return fmt.Errorf("failed to create file walker: %w", err)
	}

	files, err := fileWalker.WalkDocCFiles()
	if err != nil {
		spinner.Fail("Failed to walk DocC files")
		return fmt.Errorf("failed to walk DocC files: %w", err)
	}

	detectedModule := fileWalker.GetModuleName()
	spinner.Success(fmt.Sprintf("Found %d DocC files (module: %s)", len(files), detectedModule))
	logger.Info("found DocC files",
		zap.Int("count", len(files)),
		zap.String("module", detectedModule),
	)

	// Step 2: Parse all DocC JSON files
	spinner = ui.NewSpinner("Parsing DocC JSON files...")
	spinner.Start()

	logger.Info("parsing DocC JSON files...")
	doccParser := parser.NewDoccParser(logger)
	if err := doccParser.ParseFiles(files); err != nil {
		spinner.Fail("Failed to parse files")
		return fmt.Errorf("failed to parse files: %w", err)
	}

	allSymbols := doccParser.GetAllSymbols()
	spinner.Success(fmt.Sprintf("Parsed %d symbols", len(allSymbols)))
	logger.Info("parsed symbols", zap.Int("count", len(allSymbols)))

	// Step 3: Setup transformation components
	tokenBuilder := parser.NewTokenBuilder()

	// Parse custom protocol filters
	var customFilters []string
	if filterProtocols != "" {
		customFilters = strings.Split(filterProtocols, ",")
		for i := range customFilters {
			customFilters[i] = strings.TrimSpace(customFilters[i])
		}
	}

	resolver := parser.NewReferenceResolver(doccParser, logger, customFilters, keepAllConformances)
	accessFilter := filter.NewAccessFilter(publicOnly)

	// Load group config if provided
	var groupConfig *config.GroupConfig
	if groupConfigPath != "" {
		if !groupByPrefix {
			return fmt.Errorf("--group-config requires --group-by-prefix to be enabled")
		}
		logger.Info("loading group configuration", zap.String("path", groupConfigPath))
		gc, err := config.LoadGroupConfig(groupConfigPath)
		if err != nil {
			return fmt.Errorf("failed to load group config: %w", err)
		}
		groupConfig = gc
		logger.Info("group configuration loaded", zap.Int("groups", len(gc.Groups)))
	}

	// Step 4: Transform to SDK schema
	spinner = ui.NewSpinner("Transforming to SDK schema...")
	spinner.Start()

	logger.Info("transforming to SDK schema...")
	trans := transformer.NewTransformer(
		doccParser,
		resolver,
		tokenBuilder,
		accessFilter,
		logger,
		groupConfig,
	)

	output, err := trans.Transform(detectedModule, groupByPrefix, includeArticles)
	if err != nil {
		spinner.Fail("Failed to transform")
		return fmt.Errorf("failed to transform: %w", err)
	}
	spinner.Success("Transformed to SDK schema")

	// Step 5: Write output JSON
	spinner = ui.NewSpinner(fmt.Sprintf("Writing output to %s...", outputPath))
	spinner.Start()

	logger.Info("writing output JSON...", zap.String("path", outputPath))
	jsonWriter := writer.NewJSONWriter(compact)
	if err := jsonWriter.Write(output, outputPath); err != nil {
		spinner.Fail("Failed to write output")
		return fmt.Errorf("failed to write output: %w", err)
	}
	spinner.Success("Output written successfully")

	logFields := []zap.Field{
		zap.String("output", outputPath),
		zap.Int("types", len(output.Modules[0].Types)),
		zap.Int("protocols", len(output.Modules[0].Protocols)),
		zap.Int("enums", len(output.Modules[0].Enums)),
	}
	if includeArticles {
		logFields = append(logFields, zap.Int("articles", len(output.Modules[0].Articles)))
	}
	logger.Info("conversion complete!", logFields...)

	// Print summary to stdout
	fmt.Printf("\n✓ Conversion complete!\n")
	fmt.Printf("  Output: %s\n", outputPath)
	fmt.Printf("  Types: %d\n", len(output.Modules[0].Types))
	fmt.Printf("  Protocols: %d\n", len(output.Modules[0].Protocols))
	fmt.Printf("  Enums: %d\n", len(output.Modules[0].Enums))
	if includeArticles {
		fmt.Printf("  Articles: %d\n", len(output.Modules[0].Articles))
	}
	totalSymbols := len(output.Modules[0].Types) + len(output.Modules[0].Protocols) + len(output.Modules[0].Enums)
	fmt.Printf("  Total symbols: %d\n", totalSymbols)

	return nil
}

func setupLogger(verbose bool) *zap.Logger {
	var logger *zap.Logger
	var err error

	if verbose {
		config := zap.NewDevelopmentConfig()
		config.DisableStacktrace = true
		config.OutputPaths = []string{"stderr"}
		config.ErrorOutputPaths = []string{"stderr"}
		logger, err = config.Build()
	} else {
		config := zap.NewProductionConfig()
		config.DisableStacktrace = true
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel) // Only show errors when not verbose (spinner provides user feedback)
		config.OutputPaths = []string{"stderr"}
		config.ErrorOutputPaths = []string{"stderr"}
		logger, err = config.Build()
	}

	if err != nil {
		panic(fmt.Sprintf("failed to create logger: %v", err))
	}

	return logger
}
