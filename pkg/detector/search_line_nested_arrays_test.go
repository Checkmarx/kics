package detector

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Checkmarx/kics/v2/pkg/model"
	jsonParser "github.com/Checkmarx/kics/v2/pkg/parser/json"
	yamlParser "github.com/Checkmarx/kics/v2/pkg/parser/yaml"
)

func TestSearchLineNestedArrayMetadata(t *testing.T) {
	source := []byte(`resources:
- name: first
  accessControl:
    gcpIamPolicy:
      bindings:
      - role: first-role
        members:
        - first
        - second
      - role: second-role
        members:
        - third
- name: second
  accessControl:
    gcpIamPolicy:
      bindings:
      - role: third-role
        members:
        - fourth
nearby:
  values:
  - fifth
`)
	parsed, _, err := (&yamlParser.Parser{}).Parse("policy.yaml", source)
	require.NoError(t, err)
	require.Len(t, parsed, 1)
	file := &model.FileMetadata{LineInfoDocument: parsed[0]}

	for _, tc := range []struct {
		name string
		path []string
		old  int
		line int
	}{
		{
			name: "specific member in first binding",
			path: []string{"resources", "0", "accessControl", "gcpIamPolicy", "bindings", "0", "members", "1"},
			old:  -1, line: 9,
		},
		{
			name: "specific member in second binding",
			path: []string{"resources", "0", "accessControl", "gcpIamPolicy", "bindings", "1", "members", "0"},
			old:  -1, line: 12,
		},
		{
			name: "member in second resource",
			path: []string{"resources", "1", "accessControl", "gcpIamPolicy", "bindings", "0", "members", "0"},
			old:  -1, line: 19,
		},
		{
			name: "list key remains on the original line",
			path: []string{"resources", "0", "accessControl", "gcpIamPolicy", "bindings", "0", "members"},
			old:  7, line: 7,
		},
		{
			name: "nearby single array",
			path: []string{"nearby", "values", "0"},
			old:  22, line: 22,
		},
		{
			name: "out-of-range member does not match",
			path: []string{"resources", "0", "accessControl", "gcpIamPolicy", "bindings", "0", "members", "2"},
			old:  -1, line: -1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, useNewID := range []bool{false, true} {
				old, line, err := GetLineBySearchLine(tc.path, file, useNewID)
				require.NoError(t, err)
				require.Equal(t, tc.old, old, "legacy ID line with useNewID=%t", useNewID)
				require.Equal(t, tc.line, line, "reported line with useNewID=%t", useNewID)
			}
		})
	}
}

func TestSearchLineNestedJSONArrayMember(t *testing.T) {
	const source = `{
  "resources": [
    {"bindings": [
      {"members": [
        "first",
        "second"
      ]}
    ]}
  ]
}`
	docs, _, err := (&jsonParser.Parser{}).Parse("policy.json", []byte(source))
	require.NoError(t, err)
	require.Len(t, docs, 1)
	file := &model.FileMetadata{LineInfoDocument: docs[0]}
	path := []string{"resources", "0", "bindings", "0", "members", "1"}
	for _, useNewID := range []bool{false, true} {
		_, line, err := GetLineBySearchLine(path, file, useNewID)
		require.NoError(t, err)
		require.Equal(t, 6, line, "useNewID=%t", useNewID)
	}
}

func TestSearchLineRootMetadataRetainsExistingMode(t *testing.T) {
	file := &model.FileMetadata{LineInfoDocument: model.Document{
		"root": model.Document{
			"_kics_lines": model.Document{
				"_kics__default": model.LineObject{Line: 14},
			},
		},
	}}
	old, line, err := GetLineBySearchLine([]string{"root"}, file, false)
	require.NoError(t, err)
	require.Equal(t, -1, old)
	require.Equal(t, -1, line)
	old, line, err = GetLineBySearchLine([]string{"root"}, file, true)
	require.NoError(t, err)
	require.Equal(t, -1, old)
	require.Equal(t, 14, line)
}

func BenchmarkSearchLineNestedArrayMetadata(b *testing.B) {
	const source = "resources:\n- bindings:\n  - members:\n    - first\n    - second\n"
	docs, _, err := (&yamlParser.Parser{}).Parse("policy.yaml", []byte(source))
	require.NoError(b, err)
	file := &model.FileMetadata{LineInfoDocument: docs[0]}
	path := []string{"resources", "0", "bindings", "0", "members", "1"}
	b.ReportAllocs()
	for b.Loop() {
		_, _, err := GetLineBySearchLine(path, file, false)
		if err != nil {
			b.Fatal(err)
		}
	}
}
