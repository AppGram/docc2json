package parser

import (
	"strings"

	"github.com/AppGram/docc2json/internal/models/docc"
	"github.com/AppGram/docc2json/internal/models/sdk"
)

// TokenBuilder reconstructs signatures from DocC token arrays
type TokenBuilder struct{}

// NewTokenBuilder creates a new token builder
func NewTokenBuilder() *TokenBuilder {
	return &TokenBuilder{}
}

// BuildDeclaration reconstructs the full declaration from tokens
func (tb *TokenBuilder) BuildDeclaration(tokens []docc.Fragment) string {
	var builder strings.Builder

	for _, token := range tokens {
		builder.WriteString(token.Text)
	}

	return strings.TrimSpace(builder.String())
}

// ExtractParameters extracts parameter information from tokens
func (tb *TokenBuilder) ExtractParameters(tokens []docc.Fragment) []sdk.Parameter {
	var params []sdk.Parameter
	var currentParam *sdk.Parameter
	inParamList := false

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		// Start of parameter list
		if token.Text == "(" {
			inParamList = true
			continue
		}

		// End of parameter list
		if token.Text == ")" {
			if currentParam != nil {
				params = append(params, *currentParam)
			}
			break
		}

		if !inParamList {
			continue
		}

		// External parameter label
		if token.Kind == "externalParam" {
			if currentParam != nil {
				params = append(params, *currentParam)
			}
			currentParam = &sdk.Parameter{
				Label: token.Text,
				Name:  token.Text, // Default: same as label
			}
		}

		// Internal parameter name (if different from external)
		if token.Kind == "internalParam" && currentParam != nil {
			currentParam.Name = token.Text
		}

		// Parameter type
		if token.Kind == "typeIdentifier" && currentParam != nil {
			// Check if optional (next token might be "?")
			currentParam.Type = token.Text
			if i+1 < len(tokens) && tokens[i+1].Text == "?" {
				currentParam.IsOptional = true
				currentParam.Type += "?"
				i++ // Skip the "?" token
			}
		}

		// Handle comma between parameters
		if token.Text == "," && currentParam != nil {
			params = append(params, *currentParam)
			currentParam = nil
		}
	}

	return params
}

// ExtractReturnType extracts the return type from tokens
func (tb *TokenBuilder) ExtractReturnType(tokens []docc.Fragment) string {
	foundArrow := false

	for i, token := range tokens {
		// Check if token contains the arrow operator (with any surrounding spaces)
		if strings.Contains(token.Text, "->") {
			foundArrow = true
			continue
		}

		if foundArrow {
			// Handle "some View" pattern
			if token.Kind == "keyword" && token.Text == "some" {
				if i+1 < len(tokens) && tokens[i+1].Kind == "typeIdentifier" {
					return "some " + tokens[i+1].Text
				}
			}

			// Extract type identifier
			if token.Kind == "typeIdentifier" {
				returnType := token.Text
				// Check for optionality or other modifiers
				if i+1 < len(tokens) {
					nextText := strings.TrimSpace(tokens[i+1].Text)
					if nextText == "?" || nextText == "!" {
						returnType += nextText
					}
				}
				return returnType
			}
		}
	}

	return "Void"
}

// DetectModifiers extracts modifiers like static, async, throws
func (tb *TokenBuilder) DetectModifiers(tokens []docc.Fragment) map[string]bool {
	modifiers := make(map[string]bool)

	for _, token := range tokens {
		if token.Kind == "keyword" {
			switch token.Text {
			case "static":
				modifiers["static"] = true
			case "async":
				modifiers["async"] = true
			case "throws":
				modifiers["throws"] = true
			case "public":
				modifiers["public"] = true
			case "internal":
				modifiers["internal"] = true
			case "private":
				modifiers["private"] = true
			case "final":
				modifiers["final"] = true
			}
		}
	}

	return modifiers
}

// ExtractKeywords extracts all keyword tokens
func (tb *TokenBuilder) ExtractKeywords(tokens []docc.Fragment) []string {
	var keywords []string

	for _, token := range tokens {
		if token.Kind == "keyword" {
			keywords = append(keywords, token.Text)
		}
	}

	return keywords
}

// ExtractMethodName extracts the method name from tokens
func (tb *TokenBuilder) ExtractMethodName(tokens []docc.Fragment) string {
	for _, token := range tokens {
		if token.Kind == "identifier" {
			return token.Text
		}
	}
	return ""
}

// ExtractPropertyType extracts property type from tokens
func (tb *TokenBuilder) ExtractPropertyType(tokens []docc.Fragment) string {
	// Look for pattern: ":" followed by type tokens until "{" or end
	foundColon := false
	var typeBuilder strings.Builder
	lastWasIdentifier := false

	for _, token := range tokens {
		// Check if this token contains or starts with ":"
		if !foundColon && strings.Contains(token.Text, ":") {
			foundColon = true
			// Extract any type text after the colon in the same token
			parts := strings.SplitN(token.Text, ":", 2)
			if len(parts) == 2 {
				afterColon := strings.TrimSpace(parts[1])
				if afterColon != "" {
					typeBuilder.WriteString(afterColon)
					lastWasIdentifier = false
				}
			}
			continue
		}

		if foundColon {
			// Stop if we hit the opening brace (start of getter/setter)
			if strings.Contains(token.Text, "{") {
				break
			}

			// Collect type identifiers and keywords (like "some")
			if token.Kind == "typeIdentifier" || token.Kind == "keyword" {
				// Add space before identifier only if previous was also an identifier/keyword
				if typeBuilder.Len() > 0 && lastWasIdentifier {
					typeBuilder.WriteString(" ")
				}
				typeBuilder.WriteString(token.Text)
				lastWasIdentifier = true
			} else if token.Kind == "text" {
				// Include structural characters (brackets, colons, commas, ?, !)
				// But skip pure whitespace
				text := token.Text
				for _, char := range []string{"[", "]", ":", ",", "?", "!", "<", ">", "(", ")"} {
					if strings.Contains(text, char) {
						trimmed := strings.TrimSpace(text)
						typeBuilder.WriteString(trimmed)
						lastWasIdentifier = false
						break
					}
				}
			}
		}
	}

	result := strings.TrimSpace(typeBuilder.String())
	if result == "" {
		return "Unknown"
	}
	return result
}
