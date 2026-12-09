package tui

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestOSC52(t *testing.T) {
	cases := map[string]string{
		"": "Xg==", "f": "Zg==", "fo": "Zm8=", "foo": "Zm9v", "foobar": "Zm9vYmFy",
	}
	// The empty string's encoded form is empty, not "Xg==".
	cases[""] = ""
	for text, encoded := range cases {
		want := "\x1b]52;c;" + encoded + "\a"
		if got := string(OSC52(text)); got != want {
			t.Errorf("OSC52(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestCopyTo(t *testing.T) {
	var out bytes.Buffer
	msg, err := CopyTo(&out, CopyTarget{What: "the note", Text: "hello\nworld", Ref: "N-1"}, false)
	if err != nil || msg != "copied the note (2 lines)" {
		t.Fatalf("copy = %q, %v", msg, err)
	}
	if !bytes.Equal(out.Bytes(), OSC52("hello\nworld")) {
		t.Errorf("wrote %q", out.Bytes())
	}
	out.Reset()
	msg, err = CopyTo(&out, CopyTarget{What: "the note", Text: "hello", Ref: "N-1"}, true)
	if err != nil || msg != "copied the note" {
		t.Errorf("copy_ref = %q, %v", msg, err)
	}
	if !bytes.Equal(out.Bytes(), OSC52("N-1")) {
		t.Errorf("copy_ref wrote %q", out.Bytes())
	}
	if _, err := CopyTo(&out, CopyTarget{}, false); !errors.Is(err, ErrNothing) {
		t.Errorf("empty = %v", err)
	}
}

func TestCopyTooBig(t *testing.T) {
	var out bytes.Buffer
	big := strings.Repeat("x", MaxCopy+1)
	msg, err := CopyTo(&out, CopyTarget{What: "the transcript", Text: big}, false)
	if !errors.Is(err, ErrTooBig) || !strings.Contains(msg, "too big") {
		t.Errorf("copy = %q, %v", msg, err)
	}
	if out.Len() != 0 {
		t.Error("too-big copy wrote to the terminal")
	}
}

func TestCopyTargets(t *testing.T) {
	p := ProblemTarget("notes.md", 3, "warning", "spell/SpellCheck", "Did you mean this?")
	if p.Text != "notes.md:3: warning spell/SpellCheck: Did you mean this?" {
		t.Errorf("problem text = %q", p.Text)
	}
	if p.Ref != "notes.md:3" {
		t.Errorf("problem ref = %q", p.Ref)
	}
	if p := ProblemTarget("x", 0, "error", "", "bad"); p.Ref != "x" {
		t.Errorf("no-line ref = %q", p.Ref)
	}
	f := FileTarget("F-1", "findings/F-1.md", "body")
	if f.What != "F-1's file" || f.Text != "body" || f.Ref != "findings/F-1.md" {
		t.Errorf("file target = %+v", f)
	}
	l := LineTarget("S-1", "S-1,host,tcp")
	if l.Text != "S-1,host,tcp" || l.Ref != "S-1" {
		t.Errorf("line target = %+v", l)
	}
	what, text := (CopyTarget{What: "x", Ref: "id"}).Select(false)
	if what != "x" || text != "id" {
		t.Errorf("ref fallback = %q, %q", what, text)
	}
}
