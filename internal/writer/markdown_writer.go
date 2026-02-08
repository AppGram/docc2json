package writer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/AppGram/docc2json/internal/models/sdk"
)

// MarkdownWriter writes SDK output as Markdown/MDX documentation files.
type MarkdownWriter struct {
	formats            []string
	includeFrontmatter bool
}

// NewMarkdownWriter creates a new Markdown writer.
// Supported formats: "md", "mdx", "both".
func NewMarkdownWriter(format string, includeFrontmatter bool) (*MarkdownWriter, error) {
	formats, err := parseMarkdownFormats(format)
	if err != nil {
		return nil, err
	}

	return &MarkdownWriter{
		formats:            formats,
		includeFrontmatter: includeFrontmatter,
	}, nil
}

// Write writes documentation files into outputDir.
func (mw *MarkdownWriter) Write(output *sdk.Output, outputDir string) error {
	if output == nil {
		return fmt.Errorf("output is nil")
	}

	if strings.TrimSpace(outputDir) == "" {
		return fmt.Errorf("output directory is required")
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	for _, ext := range mw.formats {
		if err := mw.writeFormat(output, outputDir, ext); err != nil {
			return err
		}
	}

	return nil
}

type moduleRef struct {
	Name string
	Slug string
}

func (mw *MarkdownWriter) writeFormat(output *sdk.Output, outputDir, ext string) error {
	moduleRefs := make([]moduleRef, 0, len(output.Modules))
	usedModuleSlugs := make(map[string]int)

	for _, module := range output.Modules {
		moduleSlug := uniqueSlug(sanitizeSegment(module.Name), usedModuleSlugs)
		moduleRefs = append(moduleRefs, moduleRef{Name: module.Name, Slug: moduleSlug})

		moduleDir := filepath.Join(outputDir, moduleSlug)
		if err := mw.writeModule(module, moduleDir, ext); err != nil {
			return fmt.Errorf("failed to write module %q: %w", module.Name, err)
		}
	}

	rootPath := filepath.Join(outputDir, "index."+ext)
	if err := writeTextFile(rootPath, mw.renderRootIndex(output, moduleRefs, ext)); err != nil {
		return fmt.Errorf("failed to write root index: %w", err)
	}

	return nil
}

func (mw *MarkdownWriter) writeModule(module sdk.Module, moduleDir, ext string) error {
	if err := os.MkdirAll(moduleDir, 0755); err != nil {
		return fmt.Errorf("failed to create module directory: %w", err)
	}

	if err := writeTextFile(filepath.Join(moduleDir, "index."+ext), mw.renderModuleIndex(module, ext)); err != nil {
		return fmt.Errorf("failed to write module index: %w", err)
	}

	if len(module.Types) > 0 {
		if err := mw.writeTypePages(moduleDir, module.Types, ext); err != nil {
			return err
		}
	}

	if len(module.Protocols) > 0 {
		if err := mw.writeProtocolPages(moduleDir, module.Protocols, ext); err != nil {
			return err
		}
	}

	if len(module.Enums) > 0 {
		if err := mw.writeEnumPages(moduleDir, module.Enums, ext); err != nil {
			return err
		}
	}

	if len(module.Articles) > 0 {
		if err := mw.writeArticlePages(moduleDir, module.Articles, ext); err != nil {
			return err
		}
	}

	return nil
}

func (mw *MarkdownWriter) writeTypePages(moduleDir string, types []sdk.Type, ext string) error {
	dir := filepath.Join(moduleDir, "types")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create types directory: %w", err)
	}

	items := append([]sdk.Type(nil), types...)
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	links := make([]string, 0, len(items))
	usedSlugs := make(map[string]int)
	for _, item := range items {
		slug := uniqueSlug(sanitizeSegment(item.Name), usedSlugs)
		filename := slug + "." + ext
		links = append(links, fmt.Sprintf("- [%s](./%s)", item.Name, filename))

		path := filepath.Join(dir, filename)
		if err := writeTextFile(path, mw.renderTypePage(item)); err != nil {
			return fmt.Errorf("failed to write type page %q: %w", item.Name, err)
		}
	}

	indexContent := mw.renderCategoryIndex("Types", "Classes, structs, and actors in this module.", links)
	if err := writeTextFile(filepath.Join(dir, "index."+ext), indexContent); err != nil {
		return fmt.Errorf("failed to write types index: %w", err)
	}

	return nil
}

func (mw *MarkdownWriter) writeProtocolPages(moduleDir string, protocols []sdk.Protocol, ext string) error {
	dir := filepath.Join(moduleDir, "protocols")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create protocols directory: %w", err)
	}

	items := append([]sdk.Protocol(nil), protocols...)
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	links := make([]string, 0, len(items))
	usedSlugs := make(map[string]int)
	for _, item := range items {
		slug := uniqueSlug(sanitizeSegment(item.Name), usedSlugs)
		filename := slug + "." + ext
		links = append(links, fmt.Sprintf("- [%s](./%s)", item.Name, filename))

		path := filepath.Join(dir, filename)
		if err := writeTextFile(path, mw.renderProtocolPage(item)); err != nil {
			return fmt.Errorf("failed to write protocol page %q: %w", item.Name, err)
		}
	}

	indexContent := mw.renderCategoryIndex("Protocols", "Protocol definitions and requirements.", links)
	if err := writeTextFile(filepath.Join(dir, "index."+ext), indexContent); err != nil {
		return fmt.Errorf("failed to write protocols index: %w", err)
	}

	return nil
}

func (mw *MarkdownWriter) writeEnumPages(moduleDir string, enums []sdk.Enum, ext string) error {
	dir := filepath.Join(moduleDir, "enums")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create enums directory: %w", err)
	}

	items := append([]sdk.Enum(nil), enums...)
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	links := make([]string, 0, len(items))
	usedSlugs := make(map[string]int)
	for _, item := range items {
		slug := uniqueSlug(sanitizeSegment(item.Name), usedSlugs)
		filename := slug + "." + ext
		links = append(links, fmt.Sprintf("- [%s](./%s)", item.Name, filename))

		path := filepath.Join(dir, filename)
		if err := writeTextFile(path, mw.renderEnumPage(item)); err != nil {
			return fmt.Errorf("failed to write enum page %q: %w", item.Name, err)
		}
	}

	indexContent := mw.renderCategoryIndex("Enumerations", "Enum definitions and cases.", links)
	if err := writeTextFile(filepath.Join(dir, "index."+ext), indexContent); err != nil {
		return fmt.Errorf("failed to write enums index: %w", err)
	}

	return nil
}

func (mw *MarkdownWriter) writeArticlePages(moduleDir string, articles []sdk.Article, ext string) error {
	dir := filepath.Join(moduleDir, "articles")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create articles directory: %w", err)
	}

	items := append([]sdk.Article(nil), articles...)
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})

	links := make([]string, 0, len(items))
	usedSlugs := make(map[string]int)
	for _, item := range items {
		title := strings.TrimSpace(item.Title)
		if title == "" {
			title = "Untitled Article"
		}
		slug := uniqueSlug(sanitizeSegment(title), usedSlugs)
		filename := slug + "." + ext
		links = append(links, fmt.Sprintf("- [%s](./%s)", title, filename))

		path := filepath.Join(dir, filename)
		if err := writeTextFile(path, mw.renderArticlePage(item)); err != nil {
			return fmt.Errorf("failed to write article page %q: %w", title, err)
		}
	}

	indexContent := mw.renderCategoryIndex("Articles", "Guides, overviews, and tutorials.", links)
	if err := writeTextFile(filepath.Join(dir, "index."+ext), indexContent); err != nil {
		return fmt.Errorf("failed to write articles index: %w", err)
	}

	return nil
}

func (mw *MarkdownWriter) renderRootIndex(output *sdk.Output, moduleRefs []moduleRef, ext string) string {
	var b strings.Builder

	title := "SDK Documentation"
	description := "Generated documentation from DocC SDK JSON output."
	b.WriteString(mw.renderFrontmatter(title, description))
	b.WriteString("# SDK Documentation\n\n")

	b.WriteString(fmt.Sprintf("- **SDK:** %s\n", valueOrFallback(output.Metadata.SDKName, "Unknown SDK")))
	b.WriteString(fmt.Sprintf("- **Version:** %s\n", valueOrFallback(output.Metadata.SDKVersion, "N/A")))
	b.WriteString(fmt.Sprintf("- **Platform:** %s\n", valueOrFallback(output.Metadata.Platform, "N/A")))
	b.WriteString(fmt.Sprintf("- **Language:** %s\n", valueOrFallback(output.Metadata.Language, "N/A")))
	b.WriteString(fmt.Sprintf("- **Generated:** %s\n", formatGeneratedAt(output.Metadata.GeneratedAt)))
	b.WriteString(fmt.Sprintf("- **Schema:** %s\n\n", valueOrFallback(output.SchemaVersion, "N/A")))

	if len(moduleRefs) > 0 {
		b.WriteString("## Modules\n\n")
		for _, module := range moduleRefs {
			link := normalizeLink(filepath.Join(module.Slug, "index."+ext))
			b.WriteString(fmt.Sprintf("- [%s](./%s)\n", module.Name, link))
		}
		b.WriteString("\n")
	}

	if len(output.Navigation.Categories) > 0 {
		b.WriteString("## Navigation\n\n")
		for _, category := range output.Navigation.Categories {
			b.WriteString(fmt.Sprintf("### %s\n\n", category.Title))
			if len(category.Items) == 0 {
				b.WriteString("- No items\n\n")
				continue
			}
			for _, item := range category.Items {
				b.WriteString(fmt.Sprintf("- %s\n", item))
			}
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (mw *MarkdownWriter) renderModuleIndex(module sdk.Module, ext string) string {
	var b strings.Builder

	moduleName := valueOrFallback(module.Name, "Unknown Module")
	title := moduleName
	description := fmt.Sprintf("Documentation index for %s.", moduleName)
	b.WriteString(mw.renderFrontmatter(title, description))
	b.WriteString(fmt.Sprintf("# %s\n\n", moduleName))

	b.WriteString(fmt.Sprintf("- **Types:** %d\n", len(module.Types)))
	b.WriteString(fmt.Sprintf("- **Protocols:** %d\n", len(module.Protocols)))
	b.WriteString(fmt.Sprintf("- **Enums:** %d\n", len(module.Enums)))
	b.WriteString(fmt.Sprintf("- **Articles:** %d\n\n", len(module.Articles)))

	b.WriteString("## Sections\n\n")
	if len(module.Types) > 0 {
		b.WriteString(fmt.Sprintf("- [Types](./types/index.%s)\n", ext))
	}
	if len(module.Protocols) > 0 {
		b.WriteString(fmt.Sprintf("- [Protocols](./protocols/index.%s)\n", ext))
	}
	if len(module.Enums) > 0 {
		b.WriteString(fmt.Sprintf("- [Enumerations](./enums/index.%s)\n", ext))
	}
	if len(module.Articles) > 0 {
		b.WriteString(fmt.Sprintf("- [Articles](./articles/index.%s)\n", ext))
	}
	if len(module.Types) == 0 && len(module.Protocols) == 0 && len(module.Enums) == 0 && len(module.Articles) == 0 {
		b.WriteString("- No documentation items found in this module.\n")
	}
	b.WriteString("\n")

	if len(module.Groups) > 0 {
		b.WriteString("## Groups\n\n")
		for _, group := range module.Groups {
			total := len(group.Types) + len(group.Protocols) + len(group.Enums)
			b.WriteString(fmt.Sprintf("- **%s** (%d items)\n", group.Prefix, total))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func (mw *MarkdownWriter) renderCategoryIndex(title, description string, links []string) string {
	var b strings.Builder

	b.WriteString(mw.renderFrontmatter(title, description))
	b.WriteString(fmt.Sprintf("# %s\n\n", title))

	if strings.TrimSpace(description) != "" {
		b.WriteString(description)
		b.WriteString("\n\n")
	}

	if len(links) == 0 {
		b.WriteString("- No items available.\n")
		return b.String()
	}

	for _, link := range links {
		b.WriteString(link)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}

func (mw *MarkdownWriter) renderTypePage(item sdk.Type) string {
	var b strings.Builder
	title := valueOrFallback(item.Name, "Unnamed Type")
	description := item.Description.Abstract
	b.WriteString(mw.renderFrontmatter(title, description))

	b.WriteString(fmt.Sprintf("# %s\n\n", title))
	b.WriteString(fmt.Sprintf("- **Kind:** `%s`\n", valueOrFallback(item.Kind, "type")))
	b.WriteString(fmt.Sprintf("- **Access:** `%s`\n", valueOrFallback(item.Access, "public")))
	if strings.TrimSpace(item.FullName) != "" {
		b.WriteString(fmt.Sprintf("- **Full Name:** `%s`\n", item.FullName))
	}
	b.WriteString("\n")

	appendDeclaration(&b, item.Declaration)
	appendDescription(&b, item.Description, 2)
	appendStringList(&b, "Conformances", item.Conformances)
	appendStringList(&b, "Inheritance", item.Inheritance)

	if len(item.Properties) > 0 {
		b.WriteString("## Properties\n\n")
		for _, property := range item.Properties {
			appendProperty(&b, property, 3)
		}
	}

	if len(item.Initializers) > 0 {
		b.WriteString("## Initializers\n\n")
		for _, initializer := range item.Initializers {
			appendMethod(&b, initializer, 3)
		}
	}

	if len(item.Methods) > 0 {
		b.WriteString("## Methods\n\n")
		for _, method := range item.Methods {
			appendMethod(&b, method, 3)
		}
	}

	if len(item.NestedTypes) > 0 {
		appendStringList(&b, "Nested Types", item.NestedTypes)
	}

	if len(item.TopicSections) > 0 {
		appendTopicSections(&b, item.TopicSections)
	}

	return b.String()
}

func (mw *MarkdownWriter) renderProtocolPage(item sdk.Protocol) string {
	var b strings.Builder
	title := valueOrFallback(item.Name, "Unnamed Protocol")
	description := item.Description.Abstract
	b.WriteString(mw.renderFrontmatter(title, description))

	b.WriteString(fmt.Sprintf("# %s\n\n", title))
	b.WriteString(fmt.Sprintf("- **Kind:** `%s`\n", valueOrFallback(item.Kind, "protocol")))
	b.WriteString(fmt.Sprintf("- **Access:** `%s`\n", valueOrFallback(item.Access, "public")))
	if strings.TrimSpace(item.FullName) != "" {
		b.WriteString(fmt.Sprintf("- **Full Name:** `%s`\n", item.FullName))
	}
	b.WriteString("\n")

	appendDeclaration(&b, item.Declaration)
	appendDescription(&b, item.Description, 2)
	appendStringList(&b, "Inheritance", item.Inheritance)
	appendStringList(&b, "Conforming Types", item.ConformingTypes)

	if len(item.AssociatedTypes) > 0 {
		b.WriteString("## Associated Types\n\n")
		for _, associated := range item.AssociatedTypes {
			b.WriteString(fmt.Sprintf("- `%s`", associated.Name))
			if len(associated.Constraints) > 0 {
				b.WriteString(": ")
				b.WriteString(strings.Join(associated.Constraints, ", "))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(item.Requirements) > 0 {
		b.WriteString("## Requirements\n\n")
		for _, requirement := range item.Requirements {
			appendRequirement(&b, requirement, 3)
		}
	}

	if len(item.TopicSections) > 0 {
		appendTopicSections(&b, item.TopicSections)
	}

	return b.String()
}

func (mw *MarkdownWriter) renderEnumPage(item sdk.Enum) string {
	var b strings.Builder
	title := valueOrFallback(item.Name, "Unnamed Enum")
	description := item.Description.Abstract
	b.WriteString(mw.renderFrontmatter(title, description))

	b.WriteString(fmt.Sprintf("# %s\n\n", title))
	b.WriteString(fmt.Sprintf("- **Kind:** `%s`\n", valueOrFallback(item.Kind, "enum")))
	b.WriteString(fmt.Sprintf("- **Access:** `%s`\n", valueOrFallback(item.Access, "public")))
	if strings.TrimSpace(item.FullName) != "" {
		b.WriteString(fmt.Sprintf("- **Full Name:** `%s`\n", item.FullName))
	}
	b.WriteString("\n")

	appendDeclaration(&b, item.Declaration)
	appendDescription(&b, item.Description, 2)
	appendStringList(&b, "Conformances", item.Conformances)

	if len(item.Cases) > 0 {
		b.WriteString("## Cases\n\n")
		for _, enumCase := range item.Cases {
			appendEnumCase(&b, enumCase, 3)
		}
	}

	if len(item.Properties) > 0 {
		b.WriteString("## Properties\n\n")
		for _, property := range item.Properties {
			appendProperty(&b, property, 3)
		}
	}

	if len(item.Methods) > 0 {
		b.WriteString("## Methods\n\n")
		for _, method := range item.Methods {
			appendMethod(&b, method, 3)
		}
	}

	if len(item.TopicSections) > 0 {
		appendTopicSections(&b, item.TopicSections)
	}

	return b.String()
}

func (mw *MarkdownWriter) renderArticlePage(item sdk.Article) string {
	var b strings.Builder

	title := strings.TrimSpace(item.Title)
	if title == "" {
		title = "Untitled Article"
	}
	description := item.Description.Abstract
	b.WriteString(mw.renderFrontmatter(title, description))
	b.WriteString(fmt.Sprintf("# %s\n\n", title))

	if strings.TrimSpace(item.Role) != "" {
		b.WriteString(fmt.Sprintf("- **Role:** `%s`\n\n", item.Role))
	}

	appendDescription(&b, item.Description, 2)

	if strings.TrimSpace(item.Content) != "" {
		b.WriteString("## Content\n\n")
		b.WriteString(strings.TrimSpace(item.Content))
		b.WriteString("\n\n")
	}

	if len(item.Sections) > 0 {
		b.WriteString("## Sections\n\n")
		for _, section := range item.Sections {
			heading := strings.TrimSpace(section.Title)
			if heading == "" {
				heading = "Section"
			}
			b.WriteString(fmt.Sprintf("### %s\n\n", heading))
			if strings.TrimSpace(section.Content) != "" {
				b.WriteString(strings.TrimSpace(section.Content))
				b.WriteString("\n\n")
			}
		}
	}

	return b.String()
}

func (mw *MarkdownWriter) renderFrontmatter(title, description string) string {
	if !mw.includeFrontmatter {
		return ""
	}

	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString(fmt.Sprintf("title: \"%s\"\n", escapeYAML(title)))
	if strings.TrimSpace(description) != "" {
		b.WriteString(fmt.Sprintf("description: \"%s\"\n", escapeYAML(oneLine(description))))
	}
	b.WriteString("---\n\n")
	return b.String()
}

func appendDeclaration(b *strings.Builder, declaration string) {
	if strings.TrimSpace(declaration) == "" {
		return
	}
	b.WriteString("## Declaration\n\n")
	b.WriteString("```swift\n")
	b.WriteString(strings.TrimSpace(declaration))
	b.WriteString("\n```\n\n")
}

func appendDescription(b *strings.Builder, description sdk.Description, level int) {
	if descriptionIsEmpty(description) {
		return
	}

	prefix := strings.Repeat("#", level)
	if strings.TrimSpace(description.Abstract) != "" {
		b.WriteString(fmt.Sprintf("%s Summary\n\n", prefix))
		b.WriteString(strings.TrimSpace(description.Abstract))
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(description.Discussion) != "" {
		b.WriteString(fmt.Sprintf("%s Discussion\n\n", prefix))
		b.WriteString(strings.TrimSpace(description.Discussion))
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(description.ReturnValue) != "" {
		b.WriteString(fmt.Sprintf("%s Returns\n\n", prefix))
		b.WriteString(strings.TrimSpace(description.ReturnValue))
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(description.Throws) != "" {
		b.WriteString(fmt.Sprintf("%s Throws\n\n", prefix))
		b.WriteString(strings.TrimSpace(description.Throws))
		b.WriteString("\n\n")
	}
	if len(description.Examples) > 0 {
		b.WriteString(fmt.Sprintf("%s Examples\n\n", prefix))
		for _, example := range description.Examples {
			if strings.TrimSpace(example.Title) != "" {
				b.WriteString(fmt.Sprintf("#### %s\n\n", strings.TrimSpace(example.Title)))
			}
			if strings.TrimSpace(example.Code) != "" {
				b.WriteString("```swift\n")
				b.WriteString(strings.TrimSpace(example.Code))
				b.WriteString("\n```\n\n")
			}
		}
	}
}

func appendStringList(b *strings.Builder, title string, values []string) {
	if len(values) == 0 {
		return
	}

	items := append([]string(nil), values...)
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i]) < strings.ToLower(items[j])
	})

	b.WriteString(fmt.Sprintf("## %s\n\n", title))
	for _, item := range items {
		b.WriteString(fmt.Sprintf("- `%s`\n", item))
	}
	b.WriteString("\n")
}

func appendProperty(b *strings.Builder, property sdk.Property, level int) {
	titlePrefix := strings.Repeat("#", level)
	name := valueOrFallback(property.Name, "Unnamed Property")
	b.WriteString(fmt.Sprintf("%s `%s`\n\n", titlePrefix, name))

	b.WriteString(fmt.Sprintf("- **Access:** `%s`\n", valueOrFallback(property.Access, "public")))
	b.WriteString(fmt.Sprintf("- **Type:** `%s`\n", valueOrFallback(property.Type, "Unknown")))
	if property.IsStatic {
		b.WriteString("- **Static:** `true`\n")
	}
	b.WriteString("\n")

	if strings.TrimSpace(property.Declaration) != "" {
		b.WriteString("```swift\n")
		b.WriteString(strings.TrimSpace(property.Declaration))
		b.WriteString("\n```\n\n")
	}

	appendDescription(b, property.Description, level+1)
}

func appendMethod(b *strings.Builder, method sdk.Method, level int) {
	titlePrefix := strings.Repeat("#", level)
	name := valueOrFallback(method.Name, "Unnamed Method")
	b.WriteString(fmt.Sprintf("%s `%s`\n\n", titlePrefix, name))

	b.WriteString(fmt.Sprintf("- **Access:** `%s`\n", valueOrFallback(method.Access, "public")))
	if method.IsStatic {
		b.WriteString("- **Static:** `true`\n")
	}
	if method.IsAsync {
		b.WriteString("- **Async:** `true`\n")
	}
	if method.Throws {
		b.WriteString("- **Throws:** `true`\n")
	}
	if strings.TrimSpace(method.Signature.ReturnType) != "" {
		b.WriteString(fmt.Sprintf("- **Returns:** `%s`\n", method.Signature.ReturnType))
	}
	b.WriteString("\n")

	if strings.TrimSpace(method.Declaration) != "" {
		b.WriteString("```swift\n")
		b.WriteString(strings.TrimSpace(method.Declaration))
		b.WriteString("\n```\n\n")
	}

	if len(method.Signature.Parameters) > 0 {
		b.WriteString(fmt.Sprintf("%s Parameters\n\n", strings.Repeat("#", level+1)))
		for _, parameter := range method.Signature.Parameters {
			label := parameter.Name
			if strings.TrimSpace(parameter.Label) != "" && parameter.Label != "_" && parameter.Label != parameter.Name {
				label = parameter.Label + " " + parameter.Name
			}
			paramType := valueOrFallback(parameter.Type, "Any")
			if parameter.IsOptional && !strings.HasSuffix(paramType, "?") {
				paramType += "?"
			}

			line := fmt.Sprintf("- `%s` (`%s`)", label, paramType)
			if strings.TrimSpace(parameter.Description) != "" {
				line += fmt.Sprintf(": %s", strings.TrimSpace(parameter.Description))
			}
			if strings.TrimSpace(parameter.DefaultValue) != "" {
				line += fmt.Sprintf(" (default: `%s`)", strings.TrimSpace(parameter.DefaultValue))
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("\n")
	}

	appendDescription(b, method.Description, level+1)
}

func appendRequirement(b *strings.Builder, requirement sdk.Requirement, level int) {
	titlePrefix := strings.Repeat("#", level)
	name := valueOrFallback(requirement.Name, "Unnamed Requirement")
	b.WriteString(fmt.Sprintf("%s `%s`\n\n", titlePrefix, name))

	if strings.TrimSpace(requirement.Kind) != "" {
		b.WriteString(fmt.Sprintf("- **Kind:** `%s`\n", requirement.Kind))
	}
	if strings.TrimSpace(requirement.Signature.ReturnType) != "" {
		b.WriteString(fmt.Sprintf("- **Returns:** `%s`\n", requirement.Signature.ReturnType))
	}
	b.WriteString("\n")

	if len(requirement.Signature.Parameters) > 0 {
		b.WriteString(fmt.Sprintf("%s Parameters\n\n", strings.Repeat("#", level+1)))
		for _, parameter := range requirement.Signature.Parameters {
			label := valueOrFallback(parameter.Name, "param")
			paramType := valueOrFallback(parameter.Type, "Any")
			b.WriteString(fmt.Sprintf("- `%s` (`%s`)\n", label, paramType))
		}
		b.WriteString("\n")
	}
}

func appendEnumCase(b *strings.Builder, enumCase sdk.EnumCase, level int) {
	titlePrefix := strings.Repeat("#", level)
	name := valueOrFallback(enumCase.Name, "Unnamed Case")
	b.WriteString(fmt.Sprintf("%s `%s`\n\n", titlePrefix, name))

	if strings.TrimSpace(enumCase.RawValue) != "" {
		b.WriteString(fmt.Sprintf("- **Raw Value:** `%s`\n", enumCase.RawValue))
	}
	if strings.TrimSpace(enumCase.Description) != "" {
		b.WriteString(fmt.Sprintf("- **Description:** %s\n", strings.TrimSpace(enumCase.Description)))
	}
	b.WriteString("\n")

	if len(enumCase.AssociatedValues) > 0 {
		b.WriteString(fmt.Sprintf("%s Associated Values\n\n", strings.Repeat("#", level+1)))
		for _, value := range enumCase.AssociatedValues {
			name := valueOrFallback(value.Name, "value")
			valueType := valueOrFallback(value.Type, "Any")
			line := fmt.Sprintf("- `%s` (`%s`)", name, valueType)
			if strings.TrimSpace(value.Description) != "" {
				line += fmt.Sprintf(": %s", strings.TrimSpace(value.Description))
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("\n")
	}
}

func appendTopicSections(b *strings.Builder, sections []sdk.TopicSection) {
	if len(sections) == 0 {
		return
	}

	b.WriteString("## Topics\n\n")
	for _, section := range sections {
		title := valueOrFallback(section.Title, "Topic")
		b.WriteString(fmt.Sprintf("### %s\n\n", title))
		if len(section.Items) == 0 {
			b.WriteString("- No items\n\n")
			continue
		}
		for _, item := range section.Items {
			b.WriteString(fmt.Sprintf("- %s\n", item))
		}
		b.WriteString("\n")
	}
}

func descriptionIsEmpty(description sdk.Description) bool {
	return strings.TrimSpace(description.Abstract) == "" &&
		strings.TrimSpace(description.Discussion) == "" &&
		strings.TrimSpace(description.ReturnValue) == "" &&
		strings.TrimSpace(description.Throws) == "" &&
		len(description.Examples) == 0
}

func parseMarkdownFormats(format string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "mdx":
		return []string{"mdx"}, nil
	case "md":
		return []string{"md"}, nil
	case "both":
		return []string{"md", "mdx"}, nil
	default:
		return nil, fmt.Errorf("unsupported format %q (allowed: md, mdx, both)", format)
	}
}

func writeTextFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func sanitizeSegment(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "item"
	}

	var b strings.Builder
	lastDash := false
	for _, r := range trimmed {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
			lastDash = false
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}

	result := strings.Trim(b.String(), "-")
	if result == "" {
		return "item"
	}
	return result
}

func uniqueSlug(base string, used map[string]int) string {
	if count, exists := used[base]; exists {
		count++
		used[base] = count
		return fmt.Sprintf("%s-%d", base, count)
	}
	used[base] = 0
	return base
}

func escapeYAML(value string) string {
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
	return escaped
}

func oneLine(value string) string {
	parts := strings.Fields(strings.TrimSpace(value))
	return strings.Join(parts, " ")
}

func normalizeLink(path string) string {
	return strings.ReplaceAll(path, string(filepath.Separator), "/")
}

func valueOrFallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func formatGeneratedAt(generatedAt time.Time) string {
	if generatedAt.IsZero() {
		return "Unknown"
	}
	return generatedAt.UTC().Format(time.RFC3339)
}
