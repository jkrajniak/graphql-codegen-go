package internal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOutputWithoutPathWritesToStdout(t *testing.T) {
	output, err := NewOutput("")
	require.NoError(t, err)
	assert.IsType(t, &STDOutput{}, output)
}

func TestFileOutputKeepsExistingFileWhenFormattingFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "models.go")
	require.NoError(t, os.WriteFile(path, []byte("package old\n"), 0644))

	output, err := NewOutput(path)
	require.NoError(t, err)
	require.NoError(t, output.Write("not go code"))
	assert.Error(t, output.Close())

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "package old\n", string(content))
}

func TestFileOutputCreatesParentDirectories(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a", "b", "models.go")

	output, err := NewOutput(path)
	require.NoError(t, err)
	require.NoError(t, output.Write("package b\n"))
	require.NoError(t, output.Close())

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "package b\n", string(content))
}
