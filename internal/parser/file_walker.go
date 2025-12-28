package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileWalker handles filesystem traversal for DocC files
type FileWalker struct {
	baseDir string
	module  string
}

// NewFileWalker creates a new file walker
func NewFileWalker(inputPath string, moduleName string) (*FileWalker, error) {
	// Resolve absolute path
	absPath, err := filepath.Abs(inputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve path: %w", err)
	}

	// Check if path exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("path does not exist: %s", absPath)
	}

	fw := &FileWalker{
		baseDir: absPath,
		module:  moduleName,
	}

	return fw, nil
}

// FindDocumentationDir locates the data/documentation/[module] directory
func (fw *FileWalker) FindDocumentationDir() (string, error) {
	// Check if input is a .doccarchive
	if strings.HasSuffix(fw.baseDir, ".doccarchive") {
		docDir := filepath.Join(fw.baseDir, "data", "documentation")
		if _, err := os.Stat(docDir); err == nil {
			return docDir, nil
		}
	}

	// Check if input already contains "documentation" directory
	if strings.HasSuffix(fw.baseDir, "documentation") {
		return fw.baseDir, nil
	}

	// Check if input is a data/documentation path
	if strings.Contains(fw.baseDir, "data/documentation") || strings.Contains(fw.baseDir, "data\\documentation") {
		return fw.baseDir, nil
	}

	// Check if input is a data folder that contains documentation
	docDir := filepath.Join(fw.baseDir, "documentation")
	if _, err := os.Stat(docDir); err == nil {
		return docDir, nil
	}

	// Check if input is a docs folder
	dataDir := filepath.Join(fw.baseDir, "data", "documentation")
	if _, err := os.Stat(dataDir); err == nil {
		return dataDir, nil
	}

	return "", fmt.Errorf("could not find documentation directory in: %s", fw.baseDir)
}

// DetectModule auto-detects the module name from directory structure
func (fw *FileWalker) DetectModule(docDir string) (string, error) {
	// If module is already set, return it
	if fw.module != "" {
		return fw.module, nil
	}

	// Read the documentation directory
	entries, err := os.ReadDir(docDir)
	if err != nil {
		return "", fmt.Errorf("failed to read documentation directory: %w", err)
	}

	// Find the first directory (should be the module name)
	for _, entry := range entries {
		if entry.IsDir() {
			fw.module = entry.Name()
			return fw.module, nil
		}
	}

	return "", fmt.Errorf("no module directory found in: %s", docDir)
}

// WalkDocCFiles recursively collects all .json files in the module
func (fw *FileWalker) WalkDocCFiles() ([]string, error) {
	docDir, err := fw.FindDocumentationDir()
	if err != nil {
		return nil, err
	}

	moduleName, err := fw.DetectModule(docDir)
	if err != nil {
		return nil, err
	}

	moduleDir := filepath.Join(docDir, moduleName)
	if _, err := os.Stat(moduleDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("module directory does not exist: %s", moduleDir)
	}

	var files []string

	err = filepath.Walk(moduleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Collect only .json files
		if !info.IsDir() && strings.HasSuffix(path, ".json") {
			files = append(files, path)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return files, nil
}

// GetModuleName returns the detected or configured module name
func (fw *FileWalker) GetModuleName() string {
	return fw.module
}
