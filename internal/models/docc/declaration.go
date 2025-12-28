package docc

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
	Code          []string  `json:"code,omitempty"`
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
