package exoskeleton

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHelpForWithMagicComment(t *testing.T) {
	cmd := &shellScriptCommand{
		executableCommand: executableCommand{
			path:     filepath.Join(fixtures, "edge-cases", "help-from-magic-comments"),
			executor: defaultExecutor,
		},
	}
	entrypoint := &Entrypoint{cmds: Commands{cmd}}
	help, err := entrypoint.helpFor(cmd, nil)

	assert.NoError(t, err)
	assert.Equal(t, "USAGE: help-from-magic-comments", help)
}

func TestHelpForWithExecution(t *testing.T) {
	cmd := &executableCommand{path: filepath.Join(fixtures, "edge-cases", "help-from-execution"), executor: defaultExecutor}
	entrypoint := &Entrypoint{cmds: Commands{cmd}}
	help, err := entrypoint.helpFor(cmd, nil)

	assert.NoError(t, err)
	assert.Equal(t, "USAGE: help from execution", help)
}

func TestParseMenuArgs(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		depth int
		rest  []string
	}{
		{nil, 0, nil},
		{[]string{"--all"}, -1, nil},
		{[]string{"-a"}, -1, nil},
		{[]string{"--verbose", "build"}, 0, []string{"--verbose", "build"}},
		{[]string{"--verbose", "-a", "build"}, -1, []string{"--verbose", "build"}},
		{[]string{"--", "--all"}, 0, []string{"--", "--all"}},
		{[]string{"-a", "--", "x"}, -1, []string{"--", "x"}},
	} {
		opts, rest := ParseMenuArgs(tc.args)
		assert.Equal(t, tc.depth, opts.Depth, tc.args)
		assert.Equal(t, tc.rest, rest, tc.args)
	}
}
