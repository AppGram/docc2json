package transformer

import (
	"github.com/AppGram/docc2json/internal/models/docc"
	"github.com/AppGram/docc2json/internal/models/sdk"
)

// transformType transforms a class or struct
func (t *Transformer) transformType(symbol *docc.DoccSymbol) *sdk.Type {
	if symbol.Metadata.SymbolKind != "class" &&
		symbol.Metadata.SymbolKind != "struct" &&
		symbol.Metadata.SymbolKind != "actor" {
		return nil
	}

	sdkType := &sdk.Type{
		Kind:     symbol.Metadata.SymbolKind,
		Name:     symbol.Metadata.Title,
		FullName: symbol.Metadata.Title,
		Access:   t.filter.GetAccessLevel(symbol),
	}

	// Extract declaration
	if len(symbol.PrimaryContentSections) > 0 {
		for _, section := range symbol.PrimaryContentSections {
			if section.Kind == "declarations" && len(section.Declarations) > 0 {
				sdkType.Declaration = t.tokenBuilder.BuildDeclaration(section.Declarations[0].Tokens)
			}
		}
	}

	// Extract conformances
	sdkType.Conformances = t.resolver.ResolveConformances(symbol)

	// Extract inheritance
	sdkType.Inheritance = t.resolver.ResolveInheritance(symbol)

	// Extract description
	sdkType.Description = t.extractDescription(symbol)

	// Extract properties and methods from topic sections
	for _, topic := range symbol.TopicSections {
		switch topic.Title {
		case "Instance Properties", "Type Properties":
			for _, id := range topic.Identifiers {
				prop := t.transformProperty(id, topic.Title == "Type Properties")
				if prop != nil {
					sdkType.Properties = append(sdkType.Properties, *prop)
				}
			}
		case "Instance Methods", "Type Methods":
			for _, id := range topic.Identifiers {
				method := t.transformMethod(id, topic.Title == "Type Methods")
				if method != nil {
					sdkType.Methods = append(sdkType.Methods, *method)
				}
			}
		case "Initializers":
			for _, id := range topic.Identifiers {
				init := t.transformMethod(id, false)
				if init != nil {
					sdkType.Initializers = append(sdkType.Initializers, *init)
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
			sdkType.TopicSections = append(sdkType.TopicSections, sdk.TopicSection{
				Title: topic.Title,
				Items: items,
			})
		}
	}

	// Build relationships
	sdkType.Relationships = sdk.Relationships{
		ConformsTo:   sdkType.Conformances,
		InheritsFrom: sdkType.Inheritance,
	}

	return sdkType
}

// transformProperty transforms a property
func (t *Transformer) transformProperty(refURL string, isStatic bool) *sdk.Property {
	symbol, ok := t.resolver.ResolveReference(refURL)
	if !ok {
		return nil
	}

	// Skip if not included by filter
	if !t.filter.ShouldInclude(symbol) {
		return nil
	}

	if symbol.Metadata.SymbolKind != "var" && symbol.Metadata.SymbolKind != "property" {
		return nil
	}

	prop := &sdk.Property{
		Name:     symbol.Metadata.Title,
		IsStatic: isStatic,
		Access:   t.filter.GetAccessLevel(symbol),
	}

	// Extract declaration and type
	if len(symbol.PrimaryContentSections) > 0 {
		for _, section := range symbol.PrimaryContentSections {
			if section.Kind == "declarations" && len(section.Declarations) > 0 {
				tokens := section.Declarations[0].Tokens
				prop.Declaration = t.tokenBuilder.BuildDeclaration(tokens)
				prop.Type = t.tokenBuilder.ExtractPropertyType(tokens)

				// Extract keywords
				keywords := t.tokenBuilder.ExtractKeywords(tokens)
				prop.Signature = sdk.PropertySignature{
					Keywords:   keywords,
					Name:       prop.Name,
					ReturnType: prop.Type,
				}
			}
		}
	}

	// Extract description
	prop.Description = t.extractDescription(symbol)

	return prop
}
