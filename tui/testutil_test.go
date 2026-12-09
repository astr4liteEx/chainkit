package tui

import (
	"regexp"
	"strings"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

func stripANSI(text string) string {
	return ansiPattern.ReplaceAllString(text, "")
}

func plainLines(text string) []string {
	return strings.Split(stripANSI(text), "\n")
}
