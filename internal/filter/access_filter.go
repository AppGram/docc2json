package filter

import (
	"strings"

	"github.com/AppGram/docc2json/internal/models/docc"
)

// AccessFilter filters symbols based on access level
type AccessFilter struct {
	publicOnly bool
}

// NewAccessFilter creates a new access filter
func NewAccessFilter(publicOnly bool) *AccessFilter {
	return &AccessFilter{
		publicOnly: publicOnly,
	}
}

// ShouldInclude determines if a symbol should be included
func (af *AccessFilter) ShouldInclude(symbol *docc.DoccSymbol) bool {
	if !af.publicOnly {
		return true
	}

	return af.IsPublic(symbol)
}

// IsPublic determines if a symbol is public
func (af *AccessFilter) IsPublic(symbol *docc.DoccSymbol) bool {
	// Check for private/internal keywords in declaration
	if hasPrivateModifier(symbol) {
		return false
	}

	// Check naming conventions (starts with underscore)
	if strings.HasPrefix(symbol.Metadata.Title, "_") {
		return false
	}

	// Check for internal markers in external ID
	if symbol.Metadata.ExternalID != "" {
		// Swift mangles private symbols differently
		// This is a heuristic - may need refinement
		if strings.Contains(symbol.Metadata.ExternalID, "33_") || // private
			strings.Contains(symbol.Metadata.ExternalID, "LL") { // local
			return false
		}
	}

	// Default: assume public for SDK symbols
	return true
}

// GetAccessLevel determines the access level of a symbol
func (af *AccessFilter) GetAccessLevel(symbol *docc.DoccSymbol) string {
	if len(symbol.PrimaryContentSections) == 0 {
		return "public" // Default
	}

	for _, section := range symbol.PrimaryContentSections {
		if section.Kind == "declarations" {
			for _, decl := range section.Declarations {
				for _, token := range decl.Tokens {
					if token.Kind == "keyword" {
						switch token.Text {
						case "public":
							return "public"
						case "internal":
							return "internal"
						case "private":
							return "private"
						case "fileprivate":
							return "fileprivate"
						}
					}
				}
			}
		}
	}

	// Check naming convention
	if strings.HasPrefix(symbol.Metadata.Title, "_") {
		return "internal"
	}

	return "public" // Default for SDK
}

// hasPrivateModifier checks if declaration has private/internal keywords
func hasPrivateModifier(symbol *docc.DoccSymbol) bool {
	if len(symbol.PrimaryContentSections) == 0 {
		return false
	}

	for _, section := range symbol.PrimaryContentSections {
		if section.Kind == "declarations" {
			for _, decl := range section.Declarations {
				for _, token := range decl.Tokens {
					if token.Kind == "keyword" {
						if token.Text == "private" || token.Text == "internal" || token.Text == "fileprivate" {
							return true
						}
					}
				}
			}
		}
	}

	return false
}
