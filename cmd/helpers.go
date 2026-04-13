package cmd

import (
	"os/exec"
	"strings"
)

// execCommand is a wrapper to create exec.Cmd — allows test stubbing if needed.
var execCommand = exec.Command

// trimSpace trims whitespace and newlines from a string.
func trimSpace(s string) string {
	return strings.TrimSpace(s)
}
