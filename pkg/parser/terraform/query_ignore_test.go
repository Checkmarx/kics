package terraform

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParser_ParseQueryIgnoreLines(t *testing.T) {
	parser := NewDefault()
	content := []byte(`# kics-scan disable-block=query-a,query-b

# explanation
resource "aws_key_vault_secret" "without_expiry" {
  name = "one"
}

resource "aws_key_vault_secret" "with_expiry" {
  # kics-scan disable-line=query-c
  name = "two"
}
`)

	got, err := parser.ParseQueryIgnoreLines("main.tf", content)
	require.NoError(t, err)
	require.Equal(t, map[string][]int{
		"query-a": {4, 5, 6},
		"query-b": {4, 5, 6},
		"query-c": {9, 10},
	}, got)
}

func TestParser_ParseQueryIgnoreLinesInvalidContent(t *testing.T) {
	parser := NewDefault()
	got, err := parser.ParseQueryIgnoreLines("main.tf", []byte(`resource "aws_key_vault_secret" {`))
	require.Error(t, err)
	require.Nil(t, got)
}
