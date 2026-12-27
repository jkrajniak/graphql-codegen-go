package readers

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitReader_ReadsDefaultBranchOfRemote(t *testing.T) {
	dir := t.TempDir()

	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	git("init", "-q", "src")
	git("-C", "src", "symbolic-ref", "HEAD", "refs/heads/main")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "schema.gql"), []byte("scalar A\n"), 0644))
	git("-C", "src", "add", "schema.gql")
	git("-C", "src", "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false",
		"commit", "-q", "-m", "schema")
	git("clone", "-q", "--bare", "src", "repo.git")

	content, err := NewGitReader("file://" + filepath.Join(dir, "repo.git") + "/schema.gql").Read()

	require.NoError(t, err)
	assert.Equal(t, "scalar A\n", string(content))
}
