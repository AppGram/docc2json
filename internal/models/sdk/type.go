package sdk

// Type represents a class or struct
type Type struct {
	Kind          string         `json:"kind"` // "class" or "struct"
	Name          string         `json:"name"`
	FullName      string         `json:"fullName"`
	Access        string         `json:"access"` // "public", "internal", "private"
	Description   Description    `json:"description,omitempty"`
	Declaration   string         `json:"declaration"`
	Conformances  []string       `json:"conformances,omitempty"`
	Inheritance   []string       `json:"inheritance,omitempty"`
	Properties    []Property     `json:"properties,omitempty"`
	Methods       []Method       `json:"methods,omitempty"`
	Initializers  []Method       `json:"initializers,omitempty"`
	NestedTypes   []string       `json:"nestedTypes,omitempty"`
	Relationships Relationships  `json:"relationships,omitempty"`
	TopicSections []TopicSection `json:"topicSections,omitempty"`
}

// Description represents documentation
type Description struct {
	Abstract    string    `json:"abstract,omitempty"`
	Discussion  string    `json:"discussion,omitempty"`
	ReturnValue string    `json:"returnValue,omitempty"`
	Throws      string    `json:"throws,omitempty"`
	Examples    []Example `json:"examples,omitempty"`
}

// Example represents a code example
type Example struct {
	Title string `json:"title,omitempty"`
	Code  string `json:"code"`
}

// Relationships represents type relationships
type Relationships struct {
	ConformsTo   []string `json:"conformsTo,omitempty"`
	InheritsFrom []string `json:"inheritsFrom,omitempty"`
	ExtendedBy   []string `json:"extendedBy,omitempty"`
}

// TopicSection represents grouped items
type TopicSection struct {
	Title string   `json:"title"`
	Items []string `json:"items"`
}

// Extension represents a type extension
type Extension struct {
	ExtendedType       string   `json:"extendedType"`
	ExtendedTypeModule string   `json:"extendedTypeModule,omitempty"`
	Constraints        []string `json:"constraints,omitempty"`
	Methods            []Method `json:"methods,omitempty"`
	Properties         []Property `json:"properties,omitempty"`
	Description        Description `json:"description,omitempty"`
}
