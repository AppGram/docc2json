package docc

// DoccSymbol represents a complete DocC symbol from JSON
type DoccSymbol struct {
	SchemaVersion        SchemaVersion          `json:"schemaVersion"`
	Kind                 string                 `json:"kind"` // "symbol" or "article"
	Metadata             Metadata               `json:"metadata"`
	Identifier           Identifier             `json:"identifier"`
	Hierarchy            *Hierarchy             `json:"hierarchy,omitempty"`
	PrimaryContentSections []ContentSection     `json:"primaryContentSections,omitempty"`
	TopicSections        []TopicSection         `json:"topicSections,omitempty"`
	RelationshipsSections []RelationshipSection `json:"relationshipsSections,omitempty"`
	SeeAlsoSections      []SeeAlsoSection       `json:"seeAlsoSections,omitempty"`
	References           map[string]Reference   `json:"references,omitempty"`
	Sections             []interface{}          `json:"sections,omitempty"`
	Variants             []Variant              `json:"variants,omitempty"`
}

// SchemaVersion represents DocC schema version
type SchemaVersion struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
	Patch int `json:"patch"`
}

// Identifier represents a symbol identifier
type Identifier struct {
	URL               string `json:"url"`
	InterfaceLanguage string `json:"interfaceLanguage"`
}

// Hierarchy represents the symbol hierarchy
type Hierarchy struct {
	Paths [][]string `json:"paths"`
}

// TopicSection represents a group of related symbols
type TopicSection struct {
	Title       string   `json:"title"`
	Identifiers []string `json:"identifiers"`
	Generated   bool     `json:"generated,omitempty"`
	Anchor      string   `json:"anchor,omitempty"`
}

// RelationshipSection represents type relationships
type RelationshipSection struct {
	Type        string   `json:"type"` // "conformsTo", "inheritsFrom", etc.
	Title       string   `json:"title"`
	Identifiers []string `json:"identifiers"`
	Kind        string   `json:"kind,omitempty"`
}

// SeeAlsoSection represents related documentation
type SeeAlsoSection struct {
	Title       string   `json:"title"`
	Identifiers []string `json:"identifiers"`
	Generated   bool     `json:"generated,omitempty"`
	Anchor      string   `json:"anchor,omitempty"`
}

// Reference represents a referenced symbol
type Reference struct {
	Type              string     `json:"type"` // "topic", "unresolvable"
	Title             string     `json:"title"`
	Kind              string     `json:"kind,omitempty"`
	Role              string     `json:"role,omitempty"`
	URL               string     `json:"url,omitempty"`
	Abstract          []Content  `json:"abstract,omitempty"`
	Identifier        string     `json:"identifier,omitempty"`
	Fragments         []Fragment `json:"fragments,omitempty"`
	NavigatorTitle    []Fragment `json:"navigatorTitle,omitempty"`
}

// Variant represents platform/language variants
type Variant struct {
	Traits []Trait  `json:"traits"`
	Paths  []string `json:"paths"`
}

// Trait represents a variant trait
type Trait struct {
	InterfaceLanguage string `json:"interfaceLanguage,omitempty"`
}
