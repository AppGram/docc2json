package transformer

import (
	"regexp"
	"time"
	"unicode"

	"github.com/AppGram/docc2json/internal/filter"
	"github.com/AppGram/docc2json/internal/models/config"
	"github.com/AppGram/docc2json/internal/models/sdk"
	"github.com/AppGram/docc2json/internal/parser"
	"go.uber.org/zap"
)

// Transformer converts DocC symbols to SDK schema
type Transformer struct {
	parser       *parser.DoccParser
	resolver     *parser.ReferenceResolver
	tokenBuilder *parser.TokenBuilder
	filter       *filter.AccessFilter
	logger       *zap.Logger
	groupConfig  *config.GroupConfig
}

// NewTransformer creates a new transformer
func NewTransformer(
	p *parser.DoccParser,
	resolver *parser.ReferenceResolver,
	tokenBuilder *parser.TokenBuilder,
	accessFilter *filter.AccessFilter,
	logger *zap.Logger,
	groupConfig *config.GroupConfig,
) *Transformer {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &Transformer{
		parser:       p,
		resolver:     resolver,
		tokenBuilder: tokenBuilder,
		filter:       accessFilter,
		logger:       logger,
		groupConfig:  groupConfig,
	}
}

// Transform converts all parsed DocC symbols to SDK output
func (t *Transformer) Transform(moduleName string, groupByPrefix bool, includeArticles bool) (*sdk.Output, error) {
	allSymbols := t.parser.GetAllSymbols()

	var types []sdk.Type
	var protocols []sdk.Protocol
	var enums []sdk.Enum
	var articles []sdk.Article

	for _, symbol := range allSymbols {
		// Process articles if requested
		if symbol.Kind == "article" && includeArticles {
			article := t.transformArticle(symbol)
			if article != nil {
				articles = append(articles, *article)
			}
			continue
		}

		// Skip if filtered out
		if !t.filter.ShouldInclude(symbol) {
			continue
		}

		// Only process symbol kind (not articles)
		if symbol.Kind != "symbol" {
			continue
		}

		switch symbol.Metadata.SymbolKind {
		case "class", "struct", "actor":
			sdkType := t.transformType(symbol)
			if sdkType != nil {
				types = append(types, *sdkType)
			}
		case "enum":
			sdkEnum := t.transformEnum(symbol)
			if sdkEnum != nil {
				enums = append(enums, *sdkEnum)
			}
		case "protocol":
			sdkProtocol := t.transformProtocol(symbol)
			if sdkProtocol != nil {
				protocols = append(protocols, *sdkProtocol)
			}
		}
	}

	module := sdk.Module{
		Name:      moduleName,
		Types:     types,
		Protocols: protocols,
		Enums:     enums,
		Articles:  articles,
	}

	// Group by prefix if requested
	if groupByPrefix {
		module.Groups = t.groupByPrefix(types, protocols, enums)
	}

	output := &sdk.Output{
		SchemaVersion: "1.0.0",
		Metadata: sdk.Metadata{
			SDKName:     moduleName,
			Platform:    "iOS",
			Language:    "swift",
			GeneratedAt: time.Now(),
		},
		Modules:    []sdk.Module{module},
		Navigation: t.buildNavigation(types, protocols, enums, groupByPrefix),
	}

	logFields := []zap.Field{
		zap.Int("types", len(types)),
		zap.Int("protocols", len(protocols)),
		zap.Int("enums", len(enums)),
	}
	if includeArticles {
		logFields = append(logFields, zap.Int("articles", len(articles)))
	}
	t.logger.Info("transformation complete", logFields...)

	return output, nil
}

// buildNavigation builds the navigation structure
func (t *Transformer) buildNavigation(types []sdk.Type, protocols []sdk.Protocol, enums []sdk.Enum, groupByPrefix bool) sdk.Navigation {
	var categories []sdk.Category

	if groupByPrefix {
		// Build navigation grouped by prefix
		groups := t.groupByPrefix(types, protocols, enums)

		// Build categories from the ordered groups slice
		for _, group := range groups {
			var items []string
			for _, typ := range group.Types {
				items = append(items, typ.Name)
			}
			for _, proto := range group.Protocols {
				items = append(items, proto.Name)
			}
			for _, enum := range group.Enums {
				items = append(items, enum.Name)
			}
			if len(items) > 0 {
				categories = append(categories, sdk.Category{
					Title: group.Prefix,
					Items: items,
				})
			}
		}
	} else {
		// Original navigation by type kind
		if len(types) > 0 {
			var typeNames []string
			for _, typ := range types {
				typeNames = append(typeNames, typ.Name)
			}
			categories = append(categories, sdk.Category{
				Title: "Types",
				Items: typeNames,
			})
		}

		if len(protocols) > 0 {
			var protocolNames []string
			for _, proto := range protocols {
				protocolNames = append(protocolNames, proto.Name)
			}
			categories = append(categories, sdk.Category{
				Title: "Protocols",
				Items: protocolNames,
			})
		}

		if len(enums) > 0 {
			var enumNames []string
			for _, enum := range enums {
				enumNames = append(enumNames, enum.Name)
			}
			categories = append(categories, sdk.Category{
				Title: "Enumerations",
				Items: enumNames,
			})
		}
	}

	return sdk.Navigation{
		Categories: categories,
	}
}

// groupByPrefix groups types, protocols, and enums by their name prefix
// Only creates groups when 2+ items share the same prefix
func (t *Transformer) groupByPrefix(types []sdk.Type, protocols []sdk.Protocol, enums []sdk.Enum) []sdk.TypeGroup {
	// If we have a group config, use it
	if t.groupConfig != nil {
		return t.groupByConfig(types, protocols, enums)
	}

	// Otherwise, use automatic prefix extraction
	return t.groupByPrefixAutomatic(types, protocols, enums)
}

// groupByConfig groups types according to the provided configuration
func (t *Transformer) groupByConfig(types []sdk.Type, protocols []sdk.Protocol, enums []sdk.Enum) []sdk.TypeGroup {
	var finalGroups []sdk.TypeGroup
	usedTypes := make(map[string]bool)
	usedProtocols := make(map[string]bool)
	usedEnums := make(map[string]bool)

	// Process each configured group in the order specified in YAML
	for _, groupName := range t.groupConfig.Order {
		groupDef, exists := t.groupConfig.Groups[groupName]
		if !exists {
			continue
		}

		group := sdk.TypeGroup{
			Prefix: groupName,
		}

		// Match types
		for _, typ := range types {
			if groupDef.Matches(typ.Name) {
				group.Types = append(group.Types, typ)
				usedTypes[typ.Name] = true
			}
		}

		// Match protocols
		for _, proto := range protocols {
			if groupDef.Matches(proto.Name) {
				group.Protocols = append(group.Protocols, proto)
				usedProtocols[proto.Name] = true
			}
		}

		// Match enums
		for _, enum := range enums {
			if groupDef.Matches(enum.Name) {
				group.Enums = append(group.Enums, enum)
				usedEnums[enum.Name] = true
			}
		}

		// Only add group if it has items
		if len(group.Types) > 0 || len(group.Protocols) > 0 || len(group.Enums) > 0 {
			finalGroups = append(finalGroups, group)
		}
	}

	// Collect ungrouped items into "Other" group
	otherGroup := sdk.TypeGroup{Prefix: "Other"}

	for _, typ := range types {
		if !usedTypes[typ.Name] {
			otherGroup.Types = append(otherGroup.Types, typ)
		}
	}

	for _, proto := range protocols {
		if !usedProtocols[proto.Name] {
			otherGroup.Protocols = append(otherGroup.Protocols, proto)
		}
	}

	for _, enum := range enums {
		if !usedEnums[enum.Name] {
			otherGroup.Enums = append(otherGroup.Enums, enum)
		}
	}

	// Add "Other" group if it has items
	if len(otherGroup.Types) > 0 || len(otherGroup.Protocols) > 0 || len(otherGroup.Enums) > 0 {
		finalGroups = append(finalGroups, otherGroup)
	}

	return finalGroups
}

// groupByPrefixAutomatic groups types automatically by extracting prefixes
func (t *Transformer) groupByPrefixAutomatic(types []sdk.Type, protocols []sdk.Protocol, enums []sdk.Enum) []sdk.TypeGroup {
	tempGroups := make(map[string]sdk.TypeGroup)

	// First pass: group everything by prefix
	for _, typ := range types {
		prefix := extractPrefix(typ.Name)
		group := tempGroups[prefix]
		group.Prefix = prefix
		group.Types = append(group.Types, typ)
		tempGroups[prefix] = group
	}

	for _, proto := range protocols {
		prefix := extractPrefix(proto.Name)
		group := tempGroups[prefix]
		group.Prefix = prefix
		group.Protocols = append(group.Protocols, proto)
		tempGroups[prefix] = group
	}

	for _, enum := range enums {
		prefix := extractPrefix(enum.Name)
		group := tempGroups[prefix]
		group.Prefix = prefix
		group.Enums = append(group.Enums, enum)
		tempGroups[prefix] = group
	}

	// Second pass: only keep groups with 2+ total items
	// Move single items to "Other" group
	var finalGroups []sdk.TypeGroup
	otherGroup := sdk.TypeGroup{Prefix: "Other"}

	for _, group := range tempGroups {
		totalItems := len(group.Types) + len(group.Protocols) + len(group.Enums)

		if totalItems >= 2 {
			// Keep this group
			finalGroups = append(finalGroups, group)
		} else {
			// Move to "Other" group
			otherGroup.Types = append(otherGroup.Types, group.Types...)
			otherGroup.Protocols = append(otherGroup.Protocols, group.Protocols...)
			otherGroup.Enums = append(otherGroup.Enums, group.Enums...)
		}
	}

	// Add "Other" group if it has items
	if len(otherGroup.Types) > 0 || len(otherGroup.Protocols) > 0 || len(otherGroup.Enums) > 0 {
		finalGroups = append(finalGroups, otherGroup)
	}

	return finalGroups
}

// extractPrefix extracts the prefix from a type name
// For example: "SurveyMap" -> "Survey", "FormManager" -> "Form"
func extractPrefix(name string) string {
	if name == "" {
		return "Other"
	}

	// Find the first uppercase letter after the initial character
	// This handles camelCase names like "SurveyMap" -> "Survey"
	var prefix string
	for i, r := range name {
		if i == 0 {
			prefix += string(r)
			continue
		}

		if unicode.IsUpper(r) {
			// Found the boundary
			break
		}
		prefix += string(r)
	}

	// If we got the whole name (no camelCase boundary found),
	// try to extract by common patterns
	if prefix == name {
		// Try to extract by common suffixes
		suffixes := []string{"Manager", "Builder", "Handler", "Service", "Controller", "View", "Model", "Data", "Map", "List", "Set", "Config", "Configuration", "Settings", "Helper", "Utility", "Utils"}
		for _, suffix := range suffixes {
			if len(name) > len(suffix) {
				re := regexp.MustCompile(suffix + "$")
				if re.MatchString(name) {
					return name[:len(name)-len(suffix)]
				}
			}
		}

		// If no pattern matched, return the whole name
		return name
	}

	// If prefix is empty or too short, return the whole name
	if len(prefix) < 2 {
		return name
	}

	return prefix
}
