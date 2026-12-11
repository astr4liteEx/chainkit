package cpe

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]struct {
		key, version, stored, formatted string
		plain                           bool
	}{
		"cpe:/a:apache:tomcat:8.5.62":                                {"a:apache:tomcat", "8.5.62", "cpe:/a:apache:tomcat", "cpe:2.3:a:apache:tomcat:8.5.62:*:*:*:*:*:*:*", true},
		"cpe:2.3:a:apache:tomcat:8.5.62:*:*:*:*:*:*:*":               {"a:apache:tomcat", "8.5.62", "cpe:/a:apache:tomcat", "cpe:2.3:a:apache:tomcat:8.5.62:*:*:*:*:*:*:*", true},
		"CPE:/a:OpenBSD:OpenSSH":                                     {"a:openbsd:openssh", "", "cpe:/a:openbsd:openssh", "cpe:2.3:a:openbsd:openssh:*:*:*:*:*:*:*:*", true},
		"cpe:/o:canonical:ubuntu_linux:20.04:-:lts":                  {"o:canonical:ubuntu_linux", "20.04", "cpe:/o:canonical:ubuntu_linux:::lts", "cpe:2.3:o:canonical:ubuntu_linux:20.04:*:lts:*:*:*:*:*", true},
		"cpe:/a:microsoft:exchange_server:2016:cumulative_update_23": {"a:microsoft:exchange_server", "2016", "cpe:/a:microsoft:exchange_server::cumulative_update_23", "cpe:2.3:a:microsoft:exchange_server:2016:cumulative_update_23:*:*:*:*:*:*", true},
		`cpe:2.3:o:cisco:ios:15.2\(4\)e7:*:*:*:*:*:*:*`:              {"o:cisco:ios", "15.2(4)e7", "cpe:/o:cisco:ios", `cpe:2.3:o:cisco:ios:15.2\(4\)e7:*:*:*:*:*:*:*`, true},
		"cpe:/a:joomla:joomla%21:3.9":                                {"a:joomla:joomla!", "3.9", "cpe:/a:joomla:joomla%21", `cpe:2.3:a:joomla:joomla\!:3.9:*:*:*:*:*:*:*`, false},
		"x-cpe:/a:java:java:1.8":                                     {"a:java:java", "1.8", "x-cpe:/a:java:java", "cpe:2.3:a:java:java:1.8:*:*:*:*:*:*:*", false},
	} {
		n, ok := Parse(in)
		if !ok {
			t.Errorf("Parse(%q) refused", in)
			continue
		}
		if n.Key() != want.key || n.Version != want.version || n.String() != want.stored || n.Formatted(n.Version) != want.formatted || n.Plain() != want.plain {
			t.Errorf("Parse(%q) = key %s version %s stored %s formatted %s plain %v", in, n.Key(), n.Version, n.String(), n.Formatted(n.Version), n.Plain())
		}
		// What the inventory keeps reads back as the same product.
		again, ok := Parse(n.String())
		if !ok || again.Key() != n.Key() || len(again.Qualifiers) != len(n.Qualifiers) || again.Version != "" {
			t.Errorf("Parse(%q) reads back as %+v", n.String(), again)
		}
	}
	for _, in := range []string{
		"", "tomcat", "cpe:/", "cpe:/a:apache", "cpe:/x:apache:tomcat", "cpe:/ao:apache:tomcat",
		"cpe:/a:apache:tom cat", "cpe:/a:apache:%zz", "p-cpe:/a:canonical:ubuntu_linux:openssl", "cpe:2.3:a:apache",
	} {
		if n, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %+v, want a refusal", in, n)
		}
	}
}

func TestVersionWithUpdate(t *testing.T) {
	for in, want := range map[string]string{
		"cpe:/a:openbsd:openssh:8.4:p1":                              "8.4p1",
		"cpe:/a:microsoft:exchange_server:2016:cumulative_update_23": "2016cumulative_update_23",
		"cpe:/a:apache:tomcat:8.5.62":                                "",
		"cpe:/a:openbsd:openssh":                                     "",
	} {
		n, ok := Parse(in)
		if !ok || n.VersionWithUpdate() != want {
			t.Errorf("Parse(%q) VersionWithUpdate = %q, want %q", in, n.VersionWithUpdate(), want)
		}
	}
}

type formCase struct {
	Input      string   `json:"input"`
	Parsed     bool     `json:"parsed"`
	OK         bool     `json:"ok"`
	Key        string   `json:"key"`
	Part       string   `json:"part"`
	Vendor     string   `json:"vendor"`
	Product    string   `json:"product"`
	Version    string   `json:"version"`
	Qualifiers []string `json:"qualifiers"`
	Unofficial bool     `json:"unofficial"`
}

func loadForms(t testing.TB) []formCase {
	t.Helper()
	path := filepath.Join("testdata", "cpe", "forms.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read form table: %v", err)
	}
	var cases []formCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("decode form table: %v", err)
	}
	return cases
}

// TestFormTable is the shared CPE form table: 2.2, 2.3, x-cpe, wildcards,
// "-", escapes, qualifiers and case, with one expected key per form.
func TestFormTable(t *testing.T) {
	for _, tc := range loadForms(t) {
		n, ok := Parse(tc.Input)
		if ok != tc.Parsed {
			t.Errorf("Parse(%q) ok = %v, want %v", tc.Input, ok, tc.Parsed)
			continue
		}
		if !ok {
			if key, keyOK := ProductKey(tc.Input); keyOK || key != "" {
				t.Errorf("ProductKey(%q) = %q, %v, want no key", tc.Input, key, keyOK)
			}
			continue
		}
		if n.Part != tc.Part || n.Vendor != tc.Vendor || n.Product != tc.Product ||
			n.Version != tc.Version || n.Unofficial != tc.Unofficial ||
			!slices.Equal(n.Qualifiers, tc.Qualifiers) {
			t.Errorf("Parse(%q) = %+v, want part %q vendor %q product %q version %q qualifiers %q unofficial %v",
				tc.Input, n, tc.Part, tc.Vendor, tc.Product, tc.Version, tc.Qualifiers, tc.Unofficial)
		}
		key, keyOK := ProductKey(tc.Input)
		if key != tc.Key || keyOK != tc.OK {
			t.Errorf("ProductKey(%q) = %q, %v, want %q, %v", tc.Input, key, keyOK, tc.Key, tc.OK)
		}
	}
}

// The key is the product alone: two equivalent names share it, and two
// products from one vendor do not.
func TestProductKeyIgnoresVersionQualifiersAndSyntax(t *testing.T) {
	for _, group := range [][]string{
		{"cpe:/a:apache:tomcat:8.5.62", "CPE:2.3:a:apache:tomcat:8.5.63:*:*:*:*:*:*:*", "cpe:/a:apache:tomcat"},
		{"cpe:/a:joomla:joomla%21:3.9", `cpe:2.3:a:joomla:joomla\!:4.0:*:*:*:*:*:*:*`},
	} {
		first, ok := ProductKey(group[0])
		if !ok || first == "" {
			t.Fatalf("ProductKey(%q) = %q, %v", group[0], first, ok)
		}
		for _, name := range group[1:] {
			got, ok := ProductKey(name)
			if !ok || got != first {
				t.Errorf("ProductKey(%q) = %q, %v, want %q", name, got, ok, first)
			}
		}
	}
	tomcat, _ := ProductKey("cpe:/a:apache:tomcat:8.5.62")
	httpd, _ := ProductKey("cpe:/a:apache:http_server:2.4.58")
	if tomcat == httpd {
		t.Fatalf("one vendor's products share key %q", tomcat)
	}
}

func FuzzParse(f *testing.F) {
	for _, tc := range loadForms(f) {
		f.Add(tc.Input)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, ok := Parse(s)
		if !ok {
			return
		}
		if n.Part == "" {
			t.Fatalf("Parse(%q) passed with no part", s)
		}
		key, keyOK := ProductKey(s)
		if keyOK != n.Specific() || keyOK != (key != "") {
			t.Fatalf("ProductKey(%q) = %q, %v inconsistent with %+v", s, key, keyOK, n)
		}
		if keyOK && key != n.Key() {
			t.Fatalf("ProductKey(%q) = %q, want raw key %q", s, key, n.Key())
		}
	})
}
