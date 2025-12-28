package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/AppGram/docc2json/internal/models/docc"
	"go.uber.org/zap"
)

// DoccParser handles parsing of DocC JSON files
type DoccParser struct {
	logger  *zap.Logger
	symbols map[string]*docc.DoccSymbol // URL -> Symbol
	mu      sync.RWMutex
}

// NewDoccParser creates a new DocC parser
func NewDoccParser(logger *zap.Logger) *DoccParser {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &DoccParser{
		logger:  logger,
		symbols: make(map[string]*docc.DoccSymbol),
	}
}

// ParseFile parses a single DocC JSON file
func (p *DoccParser) ParseFile(path string) (*docc.DoccSymbol, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	var symbol docc.DoccSymbol
	if err := json.Unmarshal(data, &symbol); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from %s: %w", path, err)
	}

	return &symbol, nil
}

// ParseFiles parses multiple DocC JSON files in parallel
func (p *DoccParser) ParseFiles(files []string) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(files))
	symbolChan := make(chan *docc.DoccSymbol, len(files))

	// Parse files in parallel
	for _, file := range files {
		wg.Add(1)
		go func(f string) {
			defer wg.Done()

			symbol, err := p.ParseFile(f)
			if err != nil {
				p.logger.Warn("failed to parse file", zap.String("file", f), zap.Error(err))
				errChan <- err
				return
			}

			symbolChan <- symbol
		}(file)
	}

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(symbolChan)
		close(errChan)
	}()

	// Collect symbols
	for symbol := range symbolChan {
		p.mu.Lock()
		p.symbols[symbol.Identifier.URL] = symbol
		p.mu.Unlock()
	}

	// Check for errors
	var parseErrors []error
	for err := range errChan {
		parseErrors = append(parseErrors, err)
	}

	if len(parseErrors) > 0 {
		p.logger.Warn("some files failed to parse", zap.Int("errorCount", len(parseErrors)))
		// We'll continue with the symbols we were able to parse
	}

	p.logger.Info("parsing complete", zap.Int("symbolCount", len(p.symbols)))
	return nil
}

// GetSymbol retrieves a symbol by its URL
func (p *DoccParser) GetSymbol(url string) (*docc.DoccSymbol, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	symbol, ok := p.symbols[url]
	return symbol, ok
}

// GetAllSymbols returns all parsed symbols
func (p *DoccParser) GetAllSymbols() map[string]*docc.DoccSymbol {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Return a copy to avoid concurrent modification
	result := make(map[string]*docc.DoccSymbol, len(p.symbols))
	for k, v := range p.symbols {
		result[k] = v
	}
	return result
}

// GetSymbolsByKind returns symbols filtered by kind
func (p *DoccParser) GetSymbolsByKind(symbolKind string) []*docc.DoccSymbol {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []*docc.DoccSymbol
	for _, symbol := range p.symbols {
		if symbol.Metadata.SymbolKind == symbolKind {
			result = append(result, symbol)
		}
	}
	return result
}

// GetModuleReferences returns all references from module files
// Module files contain the documentation abstracts for all symbols
func (p *DoccParser) GetModuleReferences() map[string]docc.Reference {
	p.mu.RLock()
	defer p.mu.RUnlock()

	allRefs := make(map[string]docc.Reference)

	// Find all module symbols and collect their references
	for _, symbol := range p.symbols {
		if symbol.Metadata.SymbolKind == "module" {
			// Merge all references from this module
			for url, ref := range symbol.References {
				allRefs[url] = ref
			}
		}
	}

	return allRefs
}
