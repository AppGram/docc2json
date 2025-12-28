package transformer

import (
	"strings"

	"github.com/AppGram/docc2json/internal/models/docc"
	"github.com/AppGram/docc2json/internal/models/sdk"
)

// transformArticle transforms a DocC article to SDK article
func (t *Transformer) transformArticle(symbol *docc.DoccSymbol) *sdk.Article {
	if symbol.Kind != "article" {
		return nil
	}

	article := &sdk.Article{
		Title: symbol.Metadata.Title,
		Role:  symbol.Metadata.Role,
	}

	// Extract description (abstract)
	article.Description = t.extractDescription(symbol)

	// Parse content sections
	var fullContent strings.Builder
	var sections []sdk.Section

	for _, section := range symbol.PrimaryContentSections {
		if section.Kind == "content" {
			sectionContent, sectionList := t.parseArticleContent(section.Content)
			fullContent.WriteString(sectionContent)
			sections = append(sections, sectionList...)
		}
	}

	article.Content = strings.TrimSpace(fullContent.String())
	article.Sections = sections

	return article
}

// parseArticleContent parses article content and extracts sections
func (t *Transformer) parseArticleContent(content []docc.Content) (string, []sdk.Section) {
	var contentBuilder strings.Builder
	var sections []sdk.Section
	var currentSection *sdk.Section

	for _, c := range content {
		switch c.Type {
		case "heading":
			// Save previous section if any
			if currentSection != nil && currentSection.Content != "" {
				sections = append(sections, *currentSection)
			}

			// Start new section - headings can have text directly or in inlineContent
			heading := c.Text
			if heading == "" && len(c.InlineContent) > 0 {
				heading = strings.TrimSpace(t.contentToString(c.InlineContent))
			}
			heading = strings.TrimSpace(heading)

			currentSection = &sdk.Section{
				Title:  heading,
				Anchor: c.Anchor,
				Level:  c.Level,
			}

			// Add to full content
			if contentBuilder.Len() > 0 {
				contentBuilder.WriteString("\n\n")
			}
			contentBuilder.WriteString(strings.Repeat("#", c.Level))
			contentBuilder.WriteString(" ")
			contentBuilder.WriteString(heading)

		case "paragraph":
			text := t.contentToString(c.InlineContent)

			// Add to full content
			if contentBuilder.Len() > 0 {
				contentBuilder.WriteString("\n\n")
			}
			contentBuilder.WriteString(text)

			// Add to current section
			if currentSection != nil {
				if currentSection.Content != "" {
					currentSection.Content += "\n\n"
				}
				currentSection.Content += text
			}

		case "codeListing":
			code := "```"
			if c.Syntax != "" {
				code += c.Syntax
			}
			code += "\n"
			code += strings.Join(c.Code, "\n")
			code += "\n```"

			// Add to full content
			if contentBuilder.Len() > 0 {
				contentBuilder.WriteString("\n\n")
			}
			contentBuilder.WriteString(code)

			// Add to current section
			if currentSection != nil {
				if currentSection.Content != "" {
					currentSection.Content += "\n\n"
				}
				currentSection.Content += code
			}

		case "aside":
			asideText := "**" + c.Name + "**: " + t.contentToString(c.Content)

			// Add to full content
			if contentBuilder.Len() > 0 {
				contentBuilder.WriteString("\n\n")
			}
			contentBuilder.WriteString(asideText)

			// Add to current section
			if currentSection != nil {
				if currentSection.Content != "" {
					currentSection.Content += "\n\n"
				}
				currentSection.Content += asideText
			}
		}
	}

	// Add last section
	if currentSection != nil && currentSection.Content != "" {
		sections = append(sections, *currentSection)
	}

	return contentBuilder.String(), sections
}
