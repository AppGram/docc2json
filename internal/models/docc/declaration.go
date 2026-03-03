package docc

import (
	"encoding/json"
	"fmt"
)

// ContentSection represents a content section (declarations, content, etc.)
type ContentSection struct {
	Kind         string        `json:"kind"` // "declarations", "content", "parameters"
	Declarations []Declaration `json:"declarations,omitempty"`
	Content      []Content     `json:"content,omitempty"`
	Parameters   []Parameter   `json:"parameters,omitempty"`
}

// Declaration represents a code declaration
type Declaration struct {
	Tokens    []Fragment `json:"tokens"`
	Platforms []string   `json:"platforms,omitempty"`
	Languages []string   `json:"languages,omitempty"`
}

// Content represents documentation content
type Content struct {
	Type          string    `json:"type"` // "paragraph", "text", "heading", "codeListing", "codeVoice", "aside", "reference"
	Text          string    `json:"text,omitempty"`
	InlineContent []Content `json:"inlineContent,omitempty"`
	Code          CodeLines `json:"code,omitempty"`
	Syntax        string    `json:"syntax,omitempty"`
	Level         int       `json:"level,omitempty"`
	Anchor        string    `json:"anchor,omitempty"`

	// For asides (type: "aside")
	Name    string    `json:"name,omitempty"`    // "Throws", "Note", "Important", etc.
	Style   string    `json:"style,omitempty"`   // "note", "warning", etc.
	Content []Content `json:"content,omitempty"` // Nested content for asides

	// For references (type: "reference")
	Identifier string `json:"identifier,omitempty"`
	IsActive   bool   `json:"isActive,omitempty"`
}

// Parameter represents a function parameter documentation
type Parameter struct {
	Name    string    `json:"name"`
	Content []Content `json:"content"`
}

// CodeLines supports DocC "code" values encoded as either string or []string.
type CodeLines []string

// UnmarshalJSON accepts both codeVoice (`"code":"foo"`) and codeListing (`"code":[...]`).
func (c *CodeLines) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*c = CodeLines{single}
		return nil
	}

	var many []string
	if err := json.Unmarshal(data, &many); err == nil {
		*c = CodeLines(many)
		return nil
	}

	return fmt.Errorf("invalid code field type: %s", string(data))
}