package docc

// Metadata represents symbol metadata
type Metadata struct {
	Title          string     `json:"title"`
	Role           string     `json:"role"` // "symbol", "article", "collection"
	SymbolKind     string     `json:"symbolKind,omitempty"` // "class", "struct", "enum", "protocol", "func", "var"
	RoleHeading    string     `json:"roleHeading,omitempty"`
	Fragments      []Fragment `json:"fragments,omitempty"`
	NavigatorTitle []Fragment `json:"navigatorTitle,omitempty"`
	ExternalID     string     `json:"externalID,omitempty"`
	Modules        []Module   `json:"modules,omitempty"`
}

// Fragment represents a token in a declaration
type Fragment struct {
	Kind              string `json:"kind"` // "keyword", "identifier", "text", "typeIdentifier", "externalParam", "internalParam"
	Text              string `json:"text"`
	PreciseIdentifier string `json:"preciseIdentifier,omitempty"`
}

// Module represents a module reference
type Module struct {
	Name string `json:"name"`
}
