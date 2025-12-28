package sdk

// Enum represents an enumeration
type Enum struct {
	Kind          string         `json:"kind"` // "enum"
	Name          string         `json:"name"`
	FullName      string         `json:"fullName"`
	Access        string         `json:"access"`
	Description   Description    `json:"description,omitempty"`
	Declaration   string         `json:"declaration"`
	Conformances  []string       `json:"conformances,omitempty"`
	Cases         []EnumCase     `json:"cases,omitempty"`
	Properties    []Property     `json:"properties,omitempty"`
	Methods       []Method       `json:"methods,omitempty"`
	TopicSections []TopicSection `json:"topicSections,omitempty"`
}

// EnumCase represents an enum case
type EnumCase struct {
	Name             string       `json:"name"`
	RawValue         string       `json:"rawValue,omitempty"`
	Description      string       `json:"description,omitempty"`
	AssociatedValues []Parameter  `json:"associatedValues,omitempty"`
}

// Protocol represents a protocol/interface
type Protocol struct {
	Kind              string         `json:"kind"` // "protocol"
	Name              string         `json:"name"`
	FullName          string         `json:"fullName"`
	Access            string         `json:"access"`
	Description       Description    `json:"description,omitempty"`
	Declaration       string         `json:"declaration"`
	Inheritance       []string       `json:"inheritance,omitempty"`
	Requirements      []Requirement  `json:"requirements,omitempty"`
	ConformingTypes   []string       `json:"conformingTypes,omitempty"`
	AssociatedTypes   []AssociatedType `json:"associatedTypes,omitempty"`
	TopicSections     []TopicSection `json:"topicSections,omitempty"`
}

// Requirement represents a protocol requirement
type Requirement struct {
	Kind      string    `json:"kind"` // "method", "property", "initializer"
	Name      string    `json:"name"`
	Signature Signature `json:"signature,omitempty"`
}

// AssociatedType represents a protocol associated type
type AssociatedType struct {
	Name        string   `json:"name"`
	Constraints []string `json:"constraints,omitempty"`
}
