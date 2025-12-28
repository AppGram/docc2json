package transformer

import (
	"github.com/AppGram/docc2json/internal/models/docc"
	"github.com/AppGram/docc2json/internal/models/sdk"
)

// transformEnum transforms an enum
func (t *Transformer) transformEnum(symbol *docc.DoccSymbol) *sdk.Enum {
	if symbol.Metadata.SymbolKind != "enum" {
		return nil
	}

	sdkEnum := &sdk.Enum{
		Kind:     "enum",
		Name:     symbol.Metadata.Title,
		FullName: symbol.Metadata.Title,
		Access:   t.filter.GetAccessLevel(symbol),
	}

	// Extract declaration
	if len(symbol.PrimaryContentSections) > 0 {
		for _, section := range symbol.PrimaryContentSections {
			if section.Kind == "declarations" && len(section.Declarations) > 0 {
				sdkEnum.Declaration = t.tokenBuilder.BuildDeclaration(section.Declarations[0].Tokens)
			}
		}
	}

	// Extract conformances
	sdkEnum.Conformances = t.resolver.ResolveConformances(symbol)

	// Extract description
	sdkEnum.Description = t.extractDescription(symbol)

	// Extract cases, properties, and methods from topic sections
	for _, topic := range symbol.TopicSections {
		switch topic.Title {
		case "Enumeration Cases", "Cases":
			for _, id := range topic.Identifiers {
				enumCase := t.transformEnumCase(id)
				if enumCase != nil {
					sdkEnum.Cases = append(sdkEnum.Cases, *enumCase)
				}
			}
		case "Instance Properties", "Type Properties":
			for _, id := range topic.Identifiers {
				prop := t.transformProperty(id, topic.Title == "Type Properties")
				if prop != nil {
					sdkEnum.Properties = append(sdkEnum.Properties, *prop)
				}
			}
		case "Instance Methods", "Type Methods":
			for _, id := range topic.Identifiers {
				method := t.transformMethod(id, topic.Title == "Type Methods")
				if method != nil {
					sdkEnum.Methods = append(sdkEnum.Methods, *method)
				}
			}
		}
	}

	// Build topic sections for navigation
	for _, topic := range symbol.TopicSections {
		var items []string
		for _, id := range topic.Identifiers {
			name := t.resolver.ResolveReferenceName(id)
			items = append(items, name)
		}
		if len(items) > 0 {
			sdkEnum.TopicSections = append(sdkEnum.TopicSections, sdk.TopicSection{
				Title: topic.Title,
				Items: items,
			})
		}
	}

	return sdkEnum
}

// transformEnumCase transforms an enum case
func (t *Transformer) transformEnumCase(refURL string) *sdk.EnumCase {
	symbol, ok := t.resolver.ResolveReference(refURL)
	if !ok {
		return nil
	}

	// Skip if not included by filter
	if !t.filter.ShouldInclude(symbol) {
		return nil
	}

	if symbol.Metadata.SymbolKind != "case" {
		return nil
	}

	enumCase := &sdk.EnumCase{
		Name: symbol.Metadata.Title,
	}

	// Extract description
	desc := t.extractDescription(symbol)
	enumCase.Description = desc.Abstract

	// TODO: Extract raw value and associated values if present
	// This requires more complex parsing of the declaration tokens

	return enumCase
}

// transformProtocol transforms a protocol
func (t *Transformer) transformProtocol(symbol *docc.DoccSymbol) *sdk.Protocol {
	if symbol.Metadata.SymbolKind != "protocol" {
		return nil
	}

	sdkProtocol := &sdk.Protocol{
		Kind:     "protocol",
		Name:     symbol.Metadata.Title,
		FullName: symbol.Metadata.Title,
		Access:   t.filter.GetAccessLevel(symbol),
	}

	// Extract declaration
	if len(symbol.PrimaryContentSections) > 0 {
		for _, section := range symbol.PrimaryContentSections {
			if section.Kind == "declarations" && len(section.Declarations) > 0 {
				sdkProtocol.Declaration = t.tokenBuilder.BuildDeclaration(section.Declarations[0].Tokens)
			}
		}
	}

	// Extract inheritance (protocols can inherit from other protocols)
	sdkProtocol.Inheritance = t.resolver.ResolveInheritance(symbol)

	// Extract description
	sdkProtocol.Description = t.extractDescription(symbol)

	// Extract requirements from topic sections
	for _, topic := range symbol.TopicSections {
		for _, id := range topic.Identifiers {
			req := t.transformRequirement(id)
			if req != nil {
				sdkProtocol.Requirements = append(sdkProtocol.Requirements, *req)
			}
		}
	}

	// Build topic sections for navigation
	for _, topic := range symbol.TopicSections {
		var items []string
		for _, id := range topic.Identifiers {
			name := t.resolver.ResolveReferenceName(id)
			items = append(items, name)
		}
		if len(items) > 0 {
			sdkProtocol.TopicSections = append(sdkProtocol.TopicSections, sdk.TopicSection{
				Title: topic.Title,
				Items: items,
			})
		}
	}

	return sdkProtocol
}

// transformRequirement transforms a protocol requirement
func (t *Transformer) transformRequirement(refURL string) *sdk.Requirement {
	symbol, ok := t.resolver.ResolveReference(refURL)
	if !ok {
		return nil
	}

	// Skip if not included by filter
	if !t.filter.ShouldInclude(symbol) {
		return nil
	}

	req := &sdk.Requirement{
		Kind: symbol.Metadata.SymbolKind,
		Name: symbol.Metadata.Title,
	}

	// Extract signature for methods
	if symbol.Metadata.SymbolKind == "func" || symbol.Metadata.SymbolKind == "method" {
		if len(symbol.PrimaryContentSections) > 0 {
			for _, section := range symbol.PrimaryContentSections {
				if section.Kind == "declarations" && len(section.Declarations) > 0 {
					tokens := section.Declarations[0].Tokens
					modifiers := t.tokenBuilder.DetectModifiers(tokens)

					req.Signature = sdk.Signature{
						Keywords:   t.tokenBuilder.ExtractKeywords(tokens),
						Name:       t.tokenBuilder.ExtractMethodName(tokens),
						Parameters: t.tokenBuilder.ExtractParameters(tokens),
						ReturnType: t.tokenBuilder.ExtractReturnType(tokens),
						Async:      modifiers["async"],
						Throws:     modifiers["throws"],
					}
				}
			}
		}
	}

	return req
}
