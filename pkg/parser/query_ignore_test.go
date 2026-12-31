package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParser_ParseQueryIgnoreLines(t *testing.T) {
	parsers := initilizeBuilder()
	content := []byte(`# kics-scan disable-block=query-a
resource "aws_key_vault_secret" "without_expiry" {
  name = "one"
}
`)
	path := filepath.Join(t.TempDir(), "test.tf")
	require.NoError(t, os.WriteFile(path, content, 0600))

	for _, parser := range parsers {
		if _, ok := parser.extensions[".tf"]; !ok {
			continue
		}
		docs, err := parser.Parse(path, content, true, false, 15)
		require.NoError(t, err)
		require.Equal(t, map[string][]int{
			"query-a": {2, 3, 4},
		}, docs.QueryIgnoreLines)
		return
	}
	t.Fatal("terraform parser not found")
}
