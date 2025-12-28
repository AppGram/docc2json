package parser

import (
	"fmt"
	"strings"

	"github.com/AppGram/docc2json/internal/models/docc"
	"go.uber.org/zap"
)

// ReferenceResolver handles cross-reference resolution
type ReferenceResolver struct {
	parser              *DoccParser
	logger              *zap.Logger
	customFilters       []string
	keepAllConformances bool
}

// NewReferenceResolver creates a new reference resolver
func NewReferenceResolver(parser *DoccParser, logger *zap.Logger, customFilters []string, keepAllConformances bool) *ReferenceResolver {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &ReferenceResolver{
		parser:              parser,
		logger:              logger,
		customFilters:       customFilters,
		keepAllConformances: keepAllConformances,
	}
}

// ResolveReference resolves a doc:// URL to a symbol
func (rr *ReferenceResolver) ResolveReference(url string) (*docc.DoccSymbol, bool) {
	return rr.parser.GetSymbol(url)
}

// ResolveReferenceName resolves a doc:// URL to a type name
func (rr *ReferenceResolver) ResolveReferenceName(url string) string {
	symbol, ok := rr.parser.GetSymbol(url)
	if !ok {
		// Extract name from URL as fallback
		return rr.extractNameFromURL(url)
	}

	return symbol.Metadata.Title
}

// ResolveConformances resolves protocol conformances
func (rr *ReferenceResolver) ResolveConformances(symbol *docc.DoccSymbol) []string {
	var conformances []string

	for _, rel := range symbol.RelationshipsSections {
		if rel.Type == "conformsTo" {
			for _, id := range rel.Identifiers {
				// Try to resolve the reference to get the actual protocol symbol
				resolvedSymbol, ok := rr.ResolveReference(id)
				var name string

				if ok {
					// Successfully resolved - use the symbol's title as the clean name
					name = resolvedSymbol.Metadata.Title
				} else {
					// Couldn't resolve - extract name from URL
					name = rr.ResolveReferenceName(id)
				}

				// Try to unmangle the name if it's a known Swift protocol
				unmangledName := rr.unmangleProtocolName(name)

				rr.logger.Debug("processing protocol conformance",
					zap.String("original", name),
					zap.String("unmangled", unmangledName),
					zap.String("resolved", fmt.Sprintf("%v", ok)),
					zap.String("symbol", symbol.Metadata.Title))

				// Use the unmangled name
				name = unmangledName

				// Filter based on: custom filters, stdlib protocols, or obviously mangled unresolved names
				if !rr.shouldFilterProtocol(name) {
					conformances = append(conformances, name)
					rr.logger.Debug("keeping protocol conformance",
						zap.String("protocol", name),
						zap.String("symbol", symbol.Metadata.Title))
				} else {
					rr.logger.Debug("filtered protocol conformance",
						zap.String("protocol", name),
						zap.String("symbol", symbol.Metadata.Title))
				}
			}
		}
	}

	// Also check references map for conformances
	for _, ref := range symbol.References {
		if ref.Type == "topic" && ref.Role == "symbol" && ref.Kind == "protocol" {
			// This might be a conformance
			name := rr.unmangleProtocolName(ref.Title)
			if !contains(conformances, name) && !rr.shouldFilterProtocol(name) {
				conformances = append(conformances, name)
			}
		}
	}

	return conformances
}

// ResolveInheritance resolves inheritance relationships
func (rr *ReferenceResolver) ResolveInheritance(symbol *docc.DoccSymbol) []string {
	var inheritance []string

	for _, rel := range symbol.RelationshipsSections {
		if rel.Type == "inheritsFrom" {
			for _, id := range rel.Identifiers {
				name := rr.ResolveReferenceName(id)
				inheritance = append(inheritance, name)
			}
		}
	}

	return inheritance
}

// extractNameFromURL extracts a readable name from a doc:// URL
func (rr *ReferenceResolver) extractNameFromURL(url string) string {
	// Example: doc://appgramsdk.AppGramSDK/documentation/AppGramSDK/StatusType
	// Extract: StatusType

	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		lastPart := parts[len(parts)-1]
		// Remove parameter list if present
		if idx := strings.Index(lastPart, "("); idx != -1 {
			lastPart = lastPart[:idx]
		}
		return lastPart
	}

	return "Unknown"
}

// unmangleProtocolName converts mangled Swift protocol names to clean names
func (rr *ReferenceResolver) unmangleProtocolName(name string) string {
	// Mapping of known mangled Swift protocol names to their clean versions
	mangledToClean := map[string]string{
		// Sendable family
		"s8SendableP":         "Sendable",
		"Se":                  "Sendable",
		"s16SendableMetatypeP": "SendableMetatype",

		// Equatable family
		"s9EquatableP":  "Equatable",
		"SQ":            "Equatable",

		// Hashable family
		"s8HashableP":   "Hashable",
		"SH":            "Hashable",

		// Codable family
		"s8CodableP":    "Codable",
		"s9DecodableP":  "Decodable",
		"s9EncodableP":  "Encodable",

		// Identifiable
		"s12IdentifiableP": "Identifiable",
		"s14IdentifiableP": "Identifiable",

		// Other common protocols
		"s13CaseIterableP":              "CaseIterable",
		"s16RawRepresentableP":          "RawRepresentable",
		"s25CustomStringConvertibleP":   "CustomStringConvertible",
		"s30CustomDebugStringConvertibleP": "CustomDebugStringConvertible",
		"s5ErrorP":                      "Error",

		// Collection protocols
		"s10CollectionP": "Collection",
		"s8SequenceP":    "Sequence",

		// SwiftUI
		"7SwiftUI4ViewP": "View",

		// Combine
		"7Combine16ObservableObjectP": "ObservableObject",

		// Objective-C protocols
		"objc": "NSObjectProtocol",
		"ScA":  "NSSecureCoding", // Common Objective-C protocol mangling
	}

	// Check if we have a direct mapping
	if clean, ok := mangledToClean[name]; ok {
		return clean
	}

	// Return original name if no mapping found
	return name
}

// shouldFilterProtocol determines if a protocol name should be filtered out
func (rr *ReferenceResolver) shouldFilterProtocol(name string) bool {
	// If keepAllConformances is enabled, don't filter anything (for debugging)
	if rr.keepAllConformances {
		return false
	}

	// Check custom filters first
	for _, filter := range rr.customFilters {
		if name == filter {
			return true
		}
	}

	// Filter out Swift standard library and framework protocols
	if rr.isSwiftStdlibProtocol(name) {
		return true
	}

	// Only filter obviously mangled names (starting with digit, or very specific patterns)
	// Be conservative here - we'd rather keep a weird name than lose real conformance data
	if rr.isObviouslyMangled(name) {
		return true
	}

	return false
}

// isObviouslyMangled checks for clearly mangled patterns only
func (rr *ReferenceResolver) isObviouslyMangled(name string) bool {
	if name == "" || name == "Unknown" {
		return true
	}

	// Names starting with a digit are always mangled (e.g., "7SwiftUI4ViewP")
	if len(name) > 0 && name[0] >= '0' && name[0] <= '9' {
		return true
	}

	// Pattern: lowercase 's' followed immediately by digits (e.g., "s8SendableP")
	if len(name) > 2 && name[0] == 's' && name[1] >= '0' && name[1] <= '9' {
		return true
	}

	// Pattern: ends with 'P' and contains digits (likely mangled protocol)
	if len(name) > 3 && name[len(name)-1] == 'P' {
		hasDigit := false
		for _, c := range name {
			if c >= '0' && c <= '9' {
				hasDigit = true
				break
			}
		}
		if hasDigit {
			return true
		}
	}

	return false
}

// isSwiftStdlibProtocol checks if a protocol is from Swift standard library or common frameworks
func (rr *ReferenceResolver) isSwiftStdlibProtocol(name string) bool {
	stdlibProtocols := []string{
		// Swift standard library
		"Swift.Sendable",
		"Swift.SendableMetatype",
		"Swift.Equatable",
		"Swift.Hashable",
		"Swift.Codable",
		"Swift.Decodable",
		"Swift.Encodable",
		"Swift.CaseIterable",
		"Swift.RawRepresentable",
		"Sendable",
		"Equatable",
		"Hashable",
		"Codable",
		"Decodable",
		"Encodable",
		"CaseIterable",
		"RawRepresentable",
		"Identifiable",
		"CustomStringConvertible",
		"CustomDebugStringConvertible",
		"Error",

		// SwiftUI
		"SwiftUI.View",
		"View",

		// Combine
		"Combine.ObservableObject",
		"ObservableObject",
	}

	// Use exact match only - don't filter "ViewDelegate" just because it contains "View"
	for _, stdlib := range stdlibProtocols {
		if name == stdlib {
			return true
		}
	}

	return false
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
