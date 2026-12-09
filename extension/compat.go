// Package extension provides the shared extension protocol.
package extension

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/astr4liteEx/chainkit/internal/jsonvalue"
)

// CheckCompatibility checks an extension's raw requires object against the
// host's raw version record. A nil requires means there are no constraints.
// Any invalid or unrecognized requirement makes compatibility unknown and
// returns an error. The raw values are never modified, so callers can retain
// unknown members in a command listing.
func CheckCompatibility(requires, advertisement jsontext.Value) error {
	if len(requires) == 0 {
		return nil
	}
	req, err := object(requires)
	if err != nil {
		return fmt.Errorf("invalid requires: %w", err)
	}
	for _, key := range slices.Sorted(maps.Keys(req)) {
		if key != "schema_versions" && key != "format" {
			return fmt.Errorf("unknown requirement %q", key)
		}
	}
	var ranges map[string]jsontext.Value
	if raw, ok := req["schema_versions"]; ok {
		ranges, err = object(raw)
		if err != nil {
			return fmt.Errorf("invalid schema_versions requirement: %w", err)
		}
	}
	type bounds struct{ min, max int }
	parsed := make(map[string]bounds, len(ranges))
	for _, kind := range slices.Sorted(maps.Keys(ranges)) {
		if strings.TrimSpace(kind) == "" {
			return fmt.Errorf("empty required kind")
		}
		min, max, err := parseRange(ranges[kind])
		if err != nil {
			return fmt.Errorf("invalid requirement for %q: %w", kind, err)
		}
		parsed[kind] = bounds{min, max}
	}
	formatRaw, needsFormat := req["format"]
	var formatMin, formatMax int
	if needsFormat {
		formatMin, formatMax, err = parseRange(formatRaw)
		if err != nil {
			return fmt.Errorf("invalid format requirement: %w", err)
		}
	}
	if len(parsed) == 0 && !needsFormat {
		return nil
	}
	host, err := parseAdvertisement(advertisement)
	if err != nil {
		return fmt.Errorf("unknown host versions: %w", err)
	}
	for _, kind := range slices.Sorted(maps.Keys(parsed)) {
		b := parsed[kind]
		v, ok := host.kinds[kind]
		if !ok || !within(v, b.min, b.max) {
			return fmt.Errorf("host version for %q is missing or outside its required range", kind)
		}
	}
	if needsFormat && (host.format == 0 || !within(host.format, formatMin, formatMax)) {
		return fmt.Errorf("host format is missing or outside its required range")
	}
	return nil
}

func object(raw jsontext.Value) (map[string]jsontext.Value, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, fmt.Errorf("expected a JSON object")
	}
	return m, nil
}

func parseRange(raw jsontext.Value) (int, int, error) {
	m, err := object(raw)
	if err != nil {
		return 0, 0, err
	}
	var min, max int
	for _, key := range slices.Sorted(maps.Keys(m)) {
		switch key {
		case "min":
			min, err = positiveInteger(m[key])
		case "max":
			max, err = positiveInteger(m[key])
		default:
			return 0, 0, fmt.Errorf("unknown range member %q", key)
		}
		if err != nil {
			return 0, 0, fmt.Errorf("%s: %w", key, err)
		}
	}
	if min != 0 && max != 0 && min > max {
		return 0, 0, fmt.Errorf("min exceeds max")
	}
	return min, max, nil
}

func within(v, min, max int) bool {
	return (min == 0 || v >= min) && (max == 0 || v <= max)
}

type hostVersions struct {
	kinds  map[string]int
	format int
}

func parseAdvertisement(raw jsontext.Value) (hostVersions, error) {
	var host hostVersions
	m, err := object(raw)
	if err != nil {
		return host, err
	}
	var kind, version string
	if err := json.Unmarshal(m["kind"], &kind); err != nil || kind != "version" {
		return host, fmt.Errorf("not a version record")
	}
	if err := json.Unmarshal(m["version"], &version); err != nil || strings.TrimSpace(version) == "" {
		return host, fmt.Errorf("missing tool version")
	}
	if own, ok := m["schema_version"]; ok {
		v, err := positiveInteger(own)
		if err != nil || v != 1 {
			return host, fmt.Errorf("unknown version record schema")
		}
	}
	kinds, err := object(m["schema_versions"])
	if err != nil {
		return host, fmt.Errorf("invalid schema_versions")
	}
	host.kinds = make(map[string]int, len(kinds))
	for _, name := range slices.Sorted(maps.Keys(kinds)) {
		if strings.TrimSpace(name) == "" {
			return host, fmt.Errorf("empty advertised kind")
		}
		v, err := positiveInteger(kinds[name])
		if err != nil {
			return host, fmt.Errorf("invalid advertised version for %q", name)
		}
		host.kinds[name] = v
	}
	if host.kinds["version"] != 1 {
		return host, fmt.Errorf("missing or unknown version kind")
	}
	if format, ok := m["format"]; ok {
		host.format, err = positiveInteger(format)
		if err != nil {
			return host, fmt.Errorf("invalid format")
		}
	}
	return host, nil
}

func positiveInteger(raw jsontext.Value) (int, error) {
	n, err := jsonvalue.Integer(raw)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("expected a positive integer")
	}
	return n, nil
}
