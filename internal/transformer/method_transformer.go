package transformer

import (
	"strings"

	"github.com/AppGram/docc2json/internal/models/docc"
	"github.com/AppGram/docc2json/internal/models/sdk"
)

// transformMethod transforms a method or function
func (t *Transformer) transformMethod(refURL string, isStatic bool) *sdk.Method {
	symbol, ok := t.resolver.ResolveReference(refURL)
	if !ok {
		return nil
	}

	// Skip if not included by filter
	if !t.filter.ShouldInclude(symbol) {
		return nil
	}

	if symbol.Metadata.SymbolKind != "func" && symbol.Metadata.SymbolKind != "method" && symbol.Metadata.SymbolKind != "init" {
		return nil
	}

	method := &sdk.Method{
		Name:     symbol.Metadata.Title,
		IsStatic: isStatic,
		Access:   t.filter.GetAccessLevel(symbol),
	}

	// Extract declaration and signature
	if len(symbol.PrimaryContentSections) > 0 {
		for _, section := range symbol.PrimaryContentSections {
			if section.Kind == "declarations" && len(section.Declarations) > 0 {
				tokens := section.Declarations[0].Tokens
				method.Declaration = t.tokenBuilder.BuildDeclaration(tokens)

				// Detect modifiers
				modifiers := t.tokenBuilder.DetectModifiers(tokens)
				method.IsAsync = modifiers["async"]
				method.Throws = modifiers["throws"]
				if modifiers["static"] {
					method.IsStatic = true
				}

				// Build signature
				method.Signature = sdk.Signature{
					Keywords:   t.tokenBuilder.ExtractKeywords(tokens),
					Name:       t.tokenBuilder.ExtractMethodName(tokens),
					Parameters: t.tokenBuilder.ExtractParameters(tokens),
					ReturnType: t.tokenBuilder.ExtractReturnType(tokens),
					Async:      method.IsAsync,
					Throws:     method.Throws,
				}
			}

			// Extract parameter descriptions
			if section.Kind == "parameters" {
				for _, param := range section.Parameters {
					// Find matching parameter in signature
					for i := range method.Signature.Parameters {
						if method.Signature.Parameters[i].Name == param.Name || method.Signature.Parameters[i].Label == param.Name {
							method.Signature.Parameters[i].Description = t.contentToString(param.Content)
						}
					}
				}
			}
		}
	}

	// Extract description
	method.Description = t.extractDescription(symbol)

	return method
}

// extractDescription extracts documentation from content sections
func (t *Transformer) extractDescription(symbol *docc.DoccSymbol) sdk.Description {
	desc := sdk.Description{}

	// First, check module references (this is where DocC stores most documentation)
	moduleRefs := t.parser.GetModuleReferences()
	if ref, ok := moduleRefs[symbol.Identifier.URL]; ok {
		if len(ref.Abstract) > 0 {
			desc.Abstract = t.contentToString(ref.Abstract)
		}
	}

	// If not in module references, check the symbol's own reference entry
	if desc.Abstract == "" {
		if ref, ok := symbol.References[symbol.Identifier.URL]; ok {
			if len(ref.Abstract) > 0 {
				desc.Abstract = t.contentToString(ref.Abstract)
			}
		}
	}

	// Parse primaryContentSections for structured documentation
	for _, section := range symbol.PrimaryContentSections {
		if section.Kind == "content" {
			t.parseContentSection(section.Content, &desc)
		}
	}

	// Clean up
	desc.Abstract = strings.TrimSpace(desc.Abstract)
	desc.Discussion = strings.TrimSpace(desc.Discussion)
	desc.ReturnValue = strings.TrimSpace(desc.ReturnValue)
	desc.Throws = strings.TrimSpace(desc.Throws)

	return desc
}

// parseContentSection parses a content section and extracts structured documentation
func (t *Transformer) parseContentSection(content []docc.Content, desc *sdk.Description) {
	var currentSection string
	var currentContent strings.Builder

	for i, c := range content {
		switch c.Type {
		case "heading":
			// Save previous section if any
			if currentSection != "" && currentContent.Len() > 0 {
				t.assignToDescriptionField(desc, currentSection, currentContent.String())
				currentContent.Reset()
			}
			// Start new section
			// Headings can have text in either the Text field or InlineContent
			heading := strings.TrimSpace(c.Text)
			if heading == "" {
				heading = strings.TrimSpace(t.contentToString(c.InlineContent))
			}
			currentSection = heading

		case "paragraph":
			if currentContent.Len() > 0 {
				currentContent.WriteString("\n\n")
			}
			currentContent.WriteString(t.contentToString(c.InlineContent))

		case "codeListing":
			// Handle code examples
			example := sdk.Example{
				Title: currentSection,
				Code:  strings.Join(c.Code, "\n"),
			}
			desc.Examples = append(desc.Examples, example)
			currentContent.Reset()
			currentSection = ""

		case "aside":
			// Handle special sections like Throws, Note, Important, etc.
			asideName := c.Name
			asideContent := t.contentToString(c.Content)
			if asideName == "Throws" {
				desc.Throws = asideContent
			} else {
				// Add other asides to discussion
				if desc.Discussion != "" {
					desc.Discussion += "\n\n"
				}
				desc.Discussion += "**" + asideName + "**: " + asideContent
			}
		}

		// Handle last section
		if i == len(content)-1 && currentSection != "" && currentContent.Len() > 0 {
			t.assignToDescriptionField(desc, currentSection, currentContent.String())
		}
	}
}

// assignToDescriptionField assigns content to the appropriate description field based on section name
func (t *Transformer) assignToDescriptionField(desc *sdk.Description, section string, content string) {
	content = strings.TrimSpace(content)
	if content == "" {
		return
	}

	switch strings.ToLower(section) {
	case "discussion":
		if desc.Discussion != "" {
			desc.Discussion += "\n\n"
		}
		desc.Discussion += content
	case "return value", "returns":
		desc.ReturnValue = content
	default:
		// Unknown sections go to discussion
		if desc.Discussion != "" {
			desc.Discussion += "\n\n"
		}
		desc.Discussion += "**" + section + "**\n\n" + content
	}
}

// contentToString converts content array to markdown string
func (t *Transformer) contentToString(content []docc.Content) string {
	var builder strings.Builder

	for _, c := range content {
		switch c.Type {
		case "text":
			builder.WriteString(c.Text)
		case "paragraph":
			if builder.Len() > 0 {
				builder.WriteString("\n\n")
			}
			builder.WriteString(t.contentToString(c.InlineContent))
		case "heading":
			if builder.Len() > 0 {
				builder.WriteString("\n\n")
			}
			builder.WriteString(strings.Repeat("#", c.Level))
			builder.WriteString(" ")
			builder.WriteString(t.contentToString(c.InlineContent))
		case "codeListing":
			if builder.Len() > 0 {
				builder.WriteString("\n\n")
			}
			builder.WriteString("```")
			if c.Syntax != "" {
				builder.WriteString(c.Syntax)
			}
			builder.WriteString("\n")
			for _, line := range c.Code {
				builder.WriteString(line)
				builder.WriteString("\n")
			}
			builder.WriteString("```")
		case "codeVoice":
			builder.WriteString("`")
			builder.WriteString(c.Text)
			builder.WriteString("`")
		case "reference":
			// For references, try to get the title from the identifier
			if ref, ok := t.parser.GetModuleReferences()[c.Identifier]; ok {
				builder.WriteString(ref.Title)
			} else {
				// Fallback to identifier
				builder.WriteString(c.Identifier)
			}
		case "aside":
			// Asides are handled separately in parseContentSection
			// But if we encounter them here, just include their content
			builder.WriteString(t.contentToString(c.Content))
		}
	}

	return builder.String()
}
