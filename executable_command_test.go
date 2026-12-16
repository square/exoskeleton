package exoskeleton

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExecutableModuleExec(t *testing.T) {
	e, err := New(nil)
	assert.NoError(t, err)

	var ran [][]string
	summary := "A tool"
	module := &executableCommand{
		parent:     e,
		name:       "tool",
		path:       "tool",
		summary:    &summary,
		discoverer: &discoverer{maxDepth: -1},
		executor: func(c *exec.Cmd) error {
			ran = append(ran, c.Args[1:])
			return nil
		},
	}
	buildSummary := "Build the thing"
	module.cmds = Commands{&executableCommand{parent: module, name: "build", path: "tool", args: []string{"build"}, summary: &buildSummary}}

	// Identify stops at the first flag, so a module receives arguments only
	// when they begin with a flag. The module handles those itself.
	for _, args := range [][]string{
		{"--verbose", "build"},
		{"--unknown"},
		{"--all", "--verbose"},
		// "--" marks the rest as the executable's, so it is passed along too.
		{"--"},
		{"--", "--all"},
	} {
		ran = nil
		assert.NoError(t, module.Exec(e, args, nil))
		assert.Equal(t, [][]string{args}, ran, args)
	}

	// With no arguments, or only the menu's own flags, it prints the menu.
	for _, args := range [][]string{nil, {"--all"}, {"-a"}} {
		ran = nil
		assert.NoError(t, module.Exec(e, args, nil))
		assert.Empty(t, ran, args)
	}
}
