// Package cpe is the suite's one CPE parser and product-key owner. It reads
// the 2.2 URI, 2.3 formatted and Tenable x-cpe forms that scanners report and
// keeps the version and qualifiers apart from the product.
//
// The matching key is always part:vendor:product, lower-cased and unescaped.
// Parse keeps every field so a tool can write a lossless name; ProductKey
// applies the shared identity policy: the part must be a, o or h, the vendor
// and product must be specific, and a wildcard ("*" or "-") or an address is
// not a product. Version and qualifiers never change the key, but Parse keeps
// them so callers that compare versions or refuse qualifiers can do so
// explicitly.
package cpe

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

// Name is one CPE name, unescaped and in lower case.
type Name struct {
	// Part is a (application), o (operating system) or h (hardware).
	Part, Vendor, Product, Version string
	// Qualifiers are the components after the version: update, edition and
	// so on. They narrow the product, so they are never dropped.
	Qualifiers []string
	// Unofficial marks Tenable's x-cpe names, which no dictionary lists:
	// they tell two products apart in one scan and mean nothing elsewhere.
	Unofficial bool
}

const (
	uriPrefix        = "cpe:/"
	formattedPrefix  = "cpe:2.3:"
	unofficialPrefix = "x-cpe:/"
	maxField         = 200
)

// Parse reads a CPE 2.2 URI, a CPE 2.3 formatted string or Tenable's x-cpe
// form. It is mechanical: wildcards become empty fields, and a wildcard or
// address in the product is still parsed. ProductKey is the identity policy.
func Parse(s string) (Name, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	var n Name
	var fields []string
	switch {
	case strings.HasPrefix(s, formattedPrefix):
		fields = splitEscaped(s[len(formattedPrefix):])
	case strings.HasPrefix(s, uriPrefix), strings.HasPrefix(s, unofficialPrefix):
		n.Unofficial = strings.HasPrefix(s, unofficialPrefix)
		_, rest, _ := strings.Cut(s, ":/")
		for _, f := range strings.Split(rest, ":") {
			plain, err := url.PathUnescape(f)
			if err != nil {
				return Name{}, false
			}
			fields = append(fields, plain)
		}
	}
	if len(fields) < 3 || len(fields) > 11 || len(fields[0]) != 1 || !strings.Contains("aoh", fields[0]) {
		return Name{}, false
	}
	for i, f := range fields {
		if strings.ContainsAny(f, " \t\r\n") || len(f) > maxField {
			return Name{}, false
		}
		if f == "*" || f == "-" {
			fields[i] = ""
		}
	}
	n.Part, n.Vendor, n.Product = fields[0], fields[1], fields[2]
	if len(fields) > 3 {
		n.Version = fields[3]
		n.Qualifiers = fields[4:]
	}
	for len(n.Qualifiers) > 0 && n.Qualifiers[len(n.Qualifiers)-1] == "" {
		n.Qualifiers = n.Qualifiers[:len(n.Qualifiers)-1]
	}
	if len(n.Qualifiers) == 0 {
		n.Qualifiers = nil
	}
	return n, true
}

// ProductKey is the one matching rule every tool uses. It parses a CPE name
// and returns part:vendor:product when the name identifies a specific product.
// A wildcard, an address, a missing field or a malformed name returns false;
// the version and qualifiers are ignored.
func ProductKey(s string) (string, bool) {
	n, ok := Parse(s)
	if !ok {
		return "", false
	}
	return n.ProductKey()
}

// ProductKey returns this name's key under the shared identity policy.
func (n Name) ProductKey() (string, bool) {
	if !n.Specific() {
		return "", false
	}
	return n.Key(), true
}

// Key is the raw part:vendor:product key. Parse has already lower-cased and
// unescaped it and turned wildcards into empty fields. Prefer ProductKey when
// the result must identify a product.
func (n Name) Key() string { return n.Part + ":" + n.Vendor + ":" + n.Product }

// Specific reports whether the part, vendor and product name one product. An
// address or a wildcard in the vendor or product is not a product identity.
func (n Name) Specific() bool {
	return len(n.Part) == 1 && strings.Contains("aoh", n.Part) &&
		n.Vendor != "" && n.Product != "" &&
		!looksLikeAddress(n.Vendor) && !looksLikeAddress(n.Product)
}

// looksLikeAddress reports whether a field is an IPv4 or IPv6 literal. A
// vendor or product field that is an address is not a product identity; this
// is the address-refusal policy, kept here so every consumer applies it.
func looksLikeAddress(s string) bool {
	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	return net.ParseIP(s) != nil
}

// Qualified reports whether anything narrows the product beyond its version.
func (n Name) Qualified() bool { return len(n.Qualifiers) > 0 }

// VersionWithUpdate is the version a name writes as a version and an update,
// as OpenSSH's 8.4p1 is cpe:/a:openbsd:openssh:8.4:p1. It is "" unless there
// is exactly one qualifier.
func (n Name) VersionWithUpdate() string {
	if n.Version == "" || len(n.Qualifiers) != 1 {
		return ""
	}
	return n.Version + n.Qualifiers[0]
}

var plain = regexp.MustCompile(`^[a-z0-9._-]+$`)

// Plain reports whether the name needs no escaping, the only form some
// consumers take.
func (n Name) Plain() bool {
	for _, f := range append([]string{n.Vendor, n.Product}, n.Qualifiers...) {
		if f != "" && !plain.MatchString(f) {
			return false
		}
	}
	return !n.Unofficial
}

// String is the product as a CPE 2.2 URI without its version, which is how an
// inventory keeps it.
func (n Name) String() string {
	prefix := uriPrefix
	if n.Unofficial {
		prefix = unofficialPrefix
	}
	fields := []string{n.Part, escapeURI(n.Vendor), escapeURI(n.Product)}
	if n.Qualified() {
		fields = append(fields, "")
		for _, q := range n.Qualifiers {
			fields = append(fields, escapeURI(q))
		}
	}
	return prefix + strings.Join(fields, ":")
}

// escapeURI percent-encodes what a CPE 2.2 URI cannot hold.
func escapeURI(s string) string {
	return strings.NewReplacer(":", "%3a", "/", "%2f").Replace(url.PathEscape(s))
}

// Formatted is the CPE 2.3 formatted string for one version.
func (n Name) Formatted(version string) string {
	fields := []string{n.Part, escapeFormatted(n.Vendor), escapeFormatted(n.Product), escapeFormatted(strings.ToLower(version))}
	for _, q := range n.Qualifiers {
		fields = append(fields, escapeFormatted(q))
	}
	for len(fields) < 11 {
		fields = append(fields, "*")
	}
	return formattedPrefix + strings.Join(fields, ":")
}

func escapeFormatted(s string) string {
	if s == "" {
		return "*"
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '.', r == '-':
		default:
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// splitEscaped splits a formatted string at its unescaped colons and drops
// the backslashes.
func splitEscaped(s string) []string {
	var out []string
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s):
			i++
			b.WriteByte(s[i])
		case s[i] == ':':
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteByte(s[i])
		}
	}
	return append(out, b.String())
}
