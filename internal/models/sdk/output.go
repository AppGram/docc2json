package sdk

import "time"

// Output represents the complete SDK documentation output
type Output struct {
	SchemaVersion string     `json:"schemaVersion"`
	Metadata      Metadata   `json:"metadata"`
	Modules       []Module   `json:"modules"`
	Navigation    Navigation `json:"navigation"`
}

// Metadata represents SDK metadata
type Metadata struct {
	SDKName           string    `json:"sdkName"`
	SDKVersion        string    `json:"sdkVersion,omitempty"`
	Platform          string    `json:"platform"`
	Language          string    `json:"language"`
	GeneratedAt       time.Time `json:"generatedAt"`
	SourceDocCVersion string    `json:"sourceDocCVersion,omitempty"`
}

// Module represents a Swift module
type Module struct {
	Name       string        `json:"name"`
	Types      []Type        `json:"types"`
	Protocols  []Protocol    `json:"protocols"`
	Enums      []Enum        `json:"enums"`
	Extensions []Extension   `json:"extensions,omitempty"`
	Groups     []TypeGroup   `json:"groups,omitempty"`
	Articles   []Article     `json:"articles,omitempty"`
}

// TypeGroup represents a group of types with the same prefix
type TypeGroup struct {
	Prefix    string     `json:"prefix"`
	Types     []Type     `json:"types,omitempty"`
	Protocols []Protocol `json:"protocols,omitempty"`
	Enums     []Enum     `json:"enums,omitempty"`
}

// Article represents a documentation article or tutorial
type Article struct {
	Title       string      `json:"title"`
	Role        string      `json:"role"` // "article" or "sampleCode"
	Content     string      `json:"content"`
	Sections    []Section   `json:"sections,omitempty"`
	Description Description `json:"description,omitempty"`
}

// Section represents a section within an article
type Section struct {
	Title   string `json:"title"`
	Anchor  string `json:"anchor,omitempty"`
	Content string `json:"content"`
	Level   int    `json:"level,omitempty"`
}

// Navigation represents the navigation structure
type Navigation struct {
	Categories []Category `json:"categories"`
}

// Category represents a documentation category
type Category struct {
	Title string   `json:"title"`
	Items []string `json:"items"` // Type names
}
