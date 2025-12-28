package config

// GroupConfig represents the grouping configuration
type GroupConfig struct {
	Groups map[string]GroupDefinition `yaml:"groups"`
	// Order preserves the order of group names from YAML
	Order []string `yaml:"-"`
}

// GroupDefinition defines what belongs in a group
type GroupDefinition struct {
	// Explicit type names to include
	Types []string `yaml:"types,omitempty"`

	// Explicit protocol names to include
	Protocols []string `yaml:"protocols,omitempty"`

	// Explicit enum names to include
	Enums []string `yaml:"enums,omitempty"`

	// Patterns to match (supports * wildcards)
	Patterns []string `yaml:"patterns,omitempty"`

	// Description of this group (optional)
	Description string `yaml:"description,omitempty"`
}

// Matches checks if a name matches this group definition
func (g *GroupDefinition) Matches(name string) bool {
	// Check explicit lists
	for _, t := range g.Types {
		if t == name {
			return true
		}
	}
	for _, p := range g.Protocols {
		if p == name {
			return true
		}
	}
	for _, e := range g.Enums {
		if e == name {
			return true
		}
	}

	// Check patterns
	for _, pattern := range g.Patterns {
		if matchPattern(pattern, name) {
			return true
		}
	}

	return false
}

// matchPattern implements simple wildcard matching (* only)
func matchPattern(pattern, name string) bool {
	// If pattern is just *, match everything
	if pattern == "*" {
		return true
	}

	// Handle patterns like "Survey*", "*View", "*Survey*"
	if len(pattern) == 0 {
		return len(name) == 0
	}

	// Convert pattern to a simple matcher
	// For now, support prefix*, *suffix, and *infix* patterns
	if pattern[0] == '*' && pattern[len(pattern)-1] == '*' {
		// *infix* - contains
		infix := pattern[1 : len(pattern)-1]
		return contains(name, infix)
	} else if pattern[0] == '*' {
		// *suffix - ends with
		suffix := pattern[1:]
		return hasSuffix(name, suffix)
	} else if pattern[len(pattern)-1] == '*' {
		// prefix* - starts with
		prefix := pattern[:len(pattern)-1]
		return hasPrefix(name, prefix)
	}

	// Exact match
	return pattern == name
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func contains(s, substr string) bool {
	// Simple contains implementation
	if len(substr) == 0 {
		return true
	}
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
