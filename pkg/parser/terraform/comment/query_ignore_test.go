package comment

import (
	"testing"

	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/stretchr/testify/require"
)

func TestComment_QueryIgnoreLines(t *testing.T) {
	content := []byte(`# kics-scan disable-block=query-a,QUERY-B

# explanation for the following block
resource "aws_key_vault_secret" "without_expiry" {
  name = "one"
}

resource "aws_key_vault_secret" "with_expiry" {
  # kics-scan disable-line=query-c
  name = "two"
  value = "three"
}
`)

	ignore, err := ParseComments(content, "main.tf")
	require.NoError(t, err)

	file, diagnostics := hclsyntax.ParseConfig(content, "main.tf", hcl.Pos{Byte: 0, Line: 1, Column: 1})
	require.False(t, diagnostics.HasErrors())

	got := GetQueryIgnoreLines(ignore, file.Body.(*hclsyntax.Body))
	require.Equal(t, map[string][]int{
		"query-a": {4, 5, 6},
		"query-b": {4, 5, 6},
		"query-c": {9, 10},
	}, got)
}

func TestComment_QueryIgnoreLinesEmpty(t *testing.T) {
	content := []byte(`# kics-scan ignore-block
resource "aws_key_vault_secret" "without_expiry" {
  name = "one"
}

# kics-scan disable-block=
resource "aws_key_vault_secret" "with_expiry" {
  name = "two"
}
`)

	ignore, err := ParseComments(content, "main.tf")
	require.NoError(t, err)

	file, diagnostics := hclsyntax.ParseConfig(content, "main.tf", hcl.Pos{Byte: 0, Line: 1, Column: 1})
	require.False(t, diagnostics.HasErrors())

	got := GetQueryIgnoreLines(ignore, file.Body.(*hclsyntax.Body))
	require.Empty(t, got)
}

func TestComment_QueryIgnoreLinesNestedBlock(t *testing.T) {
	content := []byte(`resource "parent" "example" {
  name = "parent"

  # kics-scan disable-block=query-a
  child {
    value = "child"
  }

  other = "parent"
}
`)

	ignore, err := ParseComments(content, "main.tf")
	require.NoError(t, err)

	file, diagnostics := hclsyntax.ParseConfig(content, "main.tf", hcl.Pos{Byte: 0, Line: 1, Column: 1})
	require.False(t, diagnostics.HasErrors())

	got := GetQueryIgnoreLines(ignore, file.Body.(*hclsyntax.Body))
	require.Equal(t, map[string][]int{
		"query-a": {5, 6, 7},
	}, got)
}

func TestComment_QueryIgnoreLinesMultipleDirectives(t *testing.T) {
	content := []byte(`# kics-scan disable-line=query-a
resource "aws_key_vault_secret" "without_expiry" {
  name = "one"
}

# kics-scan disable-block=query-a
resource "aws_key_vault_secret" "with_expiry" {
  name = "two"
}
`)

	ignore, err := ParseComments(content, "main.tf")
	require.NoError(t, err)

	file, diagnostics := hclsyntax.ParseConfig(content, "main.tf", hcl.Pos{Byte: 0, Line: 1, Column: 1})
	require.False(t, diagnostics.HasErrors())

	got := GetQueryIgnoreLines(ignore, file.Body.(*hclsyntax.Body))
	require.Equal(t, map[string][]int{
		"query-a": {1, 2, 7, 8, 9},
	}, got)
}

func TestComment_QueryIgnoreDoesNotAffectIgnoreLines(t *testing.T) {
	content := []byte(`# kics-scan disable-block=query-a
resource "aws_key_vault_secret" "without_expiry" {
  name = "one"
}
`)

	ignore, err := ParseComments(content, "main.tf")
	require.NoError(t, err)

	file, diagnostics := hclsyntax.ParseConfig(content, "main.tf", hcl.Pos{Byte: 0, Line: 1, Column: 1})
	require.False(t, diagnostics.HasErrors())

	body := file.Body.(*hclsyntax.Body)
	require.Empty(t, GetIgnoreLines(ignore, body))
	require.Equal(t, map[string][]int{
		"query-a": {2, 3, 4},
	}, GetQueryIgnoreLines(ignore, body))
	require.Empty(t, ignore[model.IgnoreBlock])
}
