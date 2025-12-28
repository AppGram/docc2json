package writer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AppGram/docc2json/internal/models/sdk"
)

// JSONWriter handles writing SDK output to JSON
type JSONWriter struct {
	compact bool
}

// NewJSONWriter creates a new JSON writer
func NewJSONWriter(compact bool) *JSONWriter {
	return &JSONWriter{
		compact: compact,
	}
}

// Write writes the SDK output to a file
func (jw *JSONWriter) Write(output *sdk.Output, path string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	var data []byte
	var err error

	if jw.compact {
		data, err = json.Marshal(output)
	} else {
		data, err = json.MarshalIndent(output, "", "  ")
	}

	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
