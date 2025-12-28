package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadGroupConfig loads a group configuration from a YAML file
func LoadGroupConfig(path string) (*GroupConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config GroupConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract order from YAML
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("failed to parse YAML for order: %w", err)
	}

	// Extract group order from the YAML node structure
	config.Order = extractGroupOrder(&node)

	return &config, nil
}

// extractGroupOrder extracts the order of group names from the YAML node
func extractGroupOrder(node *yaml.Node) []string {
	var order []string

	// Navigate to the "groups" mapping
	// node.Content[0] is the document root
	if len(node.Content) > 0 {
		rootMap := node.Content[0]
		if rootMap.Kind == yaml.MappingNode {
			for i := 0; i < len(rootMap.Content); i += 2 {
				keyNode := rootMap.Content[i]
				valueNode := rootMap.Content[i+1]

				// Check if this is the "groups" key
				if keyNode.Value == "groups" && valueNode.Kind == yaml.MappingNode {
					// Iterate through the groups mapping to preserve order
					for j := 0; j < len(valueNode.Content); j += 2 {
						groupKeyNode := valueNode.Content[j]
						order = append(order, groupKeyNode.Value)
					}
					break
				}
			}
		}
	}

	return order
}
