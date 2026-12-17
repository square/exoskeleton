package exoskeleton

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/square/exoskeleton/v2/pkg/shellcomp"
	"github.com/stretchr/testify/assert"
)

func buildShellScript(t *testing.T, name string) Command {
	t.Helper()

	path := filepath.Join(fixtures, "edge-cases", name)
	info, err := os.Lstat(path)
	assert.NoError(t, err)

	d := &discoverer{maxDepth: -1, executor: defaultExecutor, cache: nullCache{}}
	cmd, err := (&ShellScriptContract{}).BuildCommand(path, fs.FileInfoToDirEntry(info), nil, d)
	assert.NoError(t, err)
	return cmd
}

// A shell script has no way to say that it ignores --complete, so completing
// it must not run it unless it opts in with '# COMPLETE: true'.
func TestShellScriptCompleteDoesNotRunScriptsThatHaveNotOptedIn(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	cmd := buildShellScript(t, "complete-not-opted-in")

	completions, directive, err := cmd.Complete(nil, []string{""}, []string{"EXOSKELETON_TEST_MARKER=" + marker})

	assert.NoError(t, err)
	assert.Empty(t, completions)
	assert.Equal(t, shellcomp.DirectiveDefault, directive)
	assert.NoFileExists(t, marker, "the script ran while completing it")
}

func TestShellScriptCompleteRunsScriptsThatHaveOptedIn(t *testing.T) {
	cmd := buildShellScript(t, "complete-opted-in")

	completions, directive, err := cmd.Complete(nil, []string{""}, nil)

	assert.NoError(t, err)
	assert.Equal(t, []string{"alpha", "beta"}, completions)
	assert.Equal(t, shellcomp.DirectiveNoFileComp, directive)
}
