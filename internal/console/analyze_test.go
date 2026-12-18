package console

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Checkmarx/kics/v2/pkg/model"
)

func TestWriteToFileCreatesTraversableParentDirectory(t *testing.T) {
	resultsPath := filepath.Join(t.TempDir(), "nested", "out", "report.json")
	results := model.AnalyzedPaths{
		Types:       []string{"Terraform"},
		Exc:         []string{},
		ExpectedLOC: 1,
		FileStats: map[string]model.FileStatistics{
			"Terraform": {FileCount: 1, TotalLOC: 1},
		},
	}

	require.NoError(t, writeToFile(resultsPath, results))

	content, err := os.ReadFile(resultsPath)
	require.NoError(t, err)
	var decoded model.AnalyzedPaths
	require.NoError(t, json.Unmarshal(content, &decoded))
	require.Equal(t, results, decoded)

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Dir(resultsPath))
		require.NoError(t, err)
		// The created directory must be searchable so that the report can be written inside it.
		require.NotZero(t, info.Mode().Perm()&0100, "directory mode %o is not traversable", info.Mode().Perm())
	}
}

func TestWriteToFilePreservesExistingDirectoryPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "existing")
	require.NoError(t, os.Mkdir(dir, 0700))
	if runtime.GOOS != "windows" {
		require.NoError(t, os.Chmod(dir, 0700))
	}
	before, err := os.Stat(dir)
	require.NoError(t, err)

	resultsPath := filepath.Join(dir, "report.json")
	require.NoError(t, writeToFile(resultsPath, model.AnalyzedPaths{Types: []string{"Terraform"}}))

	if runtime.GOOS != "windows" {
		after, err := os.Stat(dir)
		require.NoError(t, err)
		require.Equal(t, before.Mode().Perm(), after.Mode().Perm())
	}
	_, err = os.Stat(resultsPath)
	require.NoError(t, err)
}
