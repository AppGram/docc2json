package sdk

// Method represents a function or method
type Method struct {
	Name        string            `json:"name"`
	Access      string            `json:"access"`
	IsStatic    bool              `json:"isStatic"`
	IsAsync     bool              `json:"isAsync"`
	Throws      bool              `json:"throws"`
	Declaration string            `json:"declaration"`
	Signature   Signature         `json:"signature"`
	Description Description       `json:"description,omitempty"`
}

// Signature represents a method signature
type Signature struct {
	Keywords   []string    `json:"keywords,omitempty"` // "static", "async", "throws", etc.
	Name       string      `json:"name"`
	Parameters []Parameter `json:"parameters,omitempty"`
	ReturnType string      `json:"returnType"`
	Async      bool        `json:"async"`
	Throws     bool        `json:"throws"`
}

// Parameter represents a method parameter
type Parameter struct {
	Label        string `json:"label,omitempty"`        // External parameter label
	Name         string `json:"name"`                   // Internal parameter name
	Type         string `json:"type"`
	IsOptional   bool   `json:"isOptional"`
	DefaultValue string `json:"defaultValue,omitempty"`
	Description  string `json:"description,omitempty"`
}

// Property represents a property or constant
type Property struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	IsStatic    bool        `json:"isStatic"`
	Access      string      `json:"access"`
	Declaration string      `json:"declaration"`
	Description Description `json:"description,omitempty"`
	Signature   PropertySignature `json:"signature,omitempty"`
}

// PropertySignature represents a property signature
type PropertySignature struct {
	Keywords   []string `json:"keywords,omitempty"` // "static", "let", "var"
	Name       string   `json:"name"`
	ReturnType string   `json:"returnType"`
}
