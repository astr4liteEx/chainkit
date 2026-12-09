// Package term implements the terminal design in docs/design/terminal.md.
// It draws only from data supplied by its caller: terminal detection, colour
// policy and width are decided once by main, not queried by this package.
package term
