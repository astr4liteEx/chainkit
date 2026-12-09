package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// ThemeNames lists the themes the picker offers: the built-ins, then theme
// files under dir/themes A-Z. A file named like a built-in is ignored and its
// reason returned for a toast.
func ThemeNames(dir string) ([]string, []string) {
	names := BuiltinNames()
	var problems []string
	files, err := os.ReadDir(filepath.Join(dir, "themes"))
	if err != nil {
		return names, nil
	}
	var local []string
	for _, e := range files {
		name, ok := strings.CutSuffix(e.Name(), ".yaml")
		if !ok || e.IsDir() {
			continue
		}
		if IsBuiltinName(name) {
			problems = append(problems, fmt.Sprintf("themes/%s.yaml: named like a built-in theme; ignored", name))
			continue
		}
		local = append(local, name)
	}
	sort.Strings(local)
	return append(names, local...), problems
}

// LoadThemeFile reads dir/themes/<name>.yaml. Problems are recoverable parts
// that were left at their base value; an error means the file itself could
// not be read or parsed.
func LoadThemeFile(dir, name string) (ThemeSpec, []string, error) {
	if !safeThemeName(name) {
		return ThemeSpec{}, nil, fmt.Errorf("`%s` is not a theme name", name)
	}
	path := filepath.Join(dir, "themes", name+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return ThemeSpec{}, nil, err
	}
	return ParseThemeSpec(data)
}

func safeThemeName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		!strings.ContainsAny(name, `/\`) && filepath.Base(name) == name
}

// ParseThemeSpec reads one theme file's body. Unknown keys and bad colours are
// problems; every valid part is still used.
func ParseThemeSpec(data []byte) (ThemeSpec, []string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return ThemeSpec{}, nil, err
	}
	if len(root.Content) == 0 {
		return ThemeSpec{}, nil, fmt.Errorf("empty theme")
	}
	body := root.Content[0]
	if body.Kind != yaml.MappingNode {
		return ThemeSpec{}, nil, fmt.Errorf("not a map of `base`, `colors`, `severity`, `severity_scale`")
	}
	var spec ThemeSpec
	var problems []string
	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], body.Content[i+1]
		switch key.Value {
		case "base":
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" {
				problems = append(problems, "base: not a theme name")
				continue
			}
			if !safeThemeName(value.Value) {
				problems = append(problems, fmt.Sprintf("base: `%s` is not a theme name", value.Value))
				continue
			}
			spec.Base = value.Value
		case "colors":
			spec.Colours = map[string]string{}
			if value.Kind != yaml.MappingNode {
				problems = append(problems, "colors: not a map")
				continue
			}
			for j := 0; j+1 < len(value.Content); j += 2 {
				name, raw := value.Content[j], value.Content[j+1]
				if !knownToken(Token(strings.ToLower(name.Value))) {
					problems = append(problems, fmt.Sprintf("colors.%s: unknown colour (one of %s)", name.Value, tokenList()))
					continue
				}
				s, ok := scalarColour(raw)
				if !ok {
					problems = append(problems, fmt.Sprintf("colors.%s: not a colour", name.Value))
					continue
				}
				if _, err := ParseColour(s); err != nil {
					problems = append(problems, fmt.Sprintf("colors.%s: %v", name.Value, err))
					continue
				}
				spec.Colours[name.Value] = s
			}
		case "severity":
			if value.Kind != yaml.MappingNode {
				problems = append(problems, "severity: not a map")
				continue
			}
			for j := 0; j+1 < len(value.Content); j += 2 {
				pattern, raw := value.Content[j], value.Content[j+1]
				s, ok := scalarColour(raw)
				if !ok {
					problems = append(problems, fmt.Sprintf("severity.%s: not a colour", pattern.Value))
					continue
				}
				if _, err := ParseColour(s); err != nil {
					problems = append(problems, fmt.Sprintf("severity.%s: %v", pattern.Value, err))
					continue
				}
				spec.Severity = append(spec.Severity, SeverityRule{Pattern: pattern.Value, Colour: s})
			}
		case "severity_scale":
			if value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
				problems = append(problems, "severity_scale: not a list of one or more colours")
				continue
			}
			for _, raw := range value.Content {
				s, ok := scalarColour(raw)
				if !ok {
					problems = append(problems, "severity_scale: not a colour")
					spec.SeverityScale = nil
					break
				}
				if _, err := ParseColour(s); err != nil {
					problems = append(problems, fmt.Sprintf("severity_scale: %v", err))
					spec.SeverityScale = nil
					break
				}
				spec.SeverityScale = append(spec.SeverityScale, s)
			}
		default:
			problems = append(problems, fmt.Sprintf("%s: unknown key", key.Value))
		}
	}
	return spec, problems, nil
}

// scalarColour accepts the scalar forms YAML gives a colour: a string, an
// integer index or default.
func scalarColour(n *yaml.Node) (string, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return "", false
	}
	switch n.Tag {
	case "!!str", "!!int":
		return n.Value, true
	default:
		return "", false
	}
}
