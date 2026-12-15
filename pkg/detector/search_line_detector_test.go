package detector

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Checkmarx/kics/v2/pkg/model"
	jsonParser "github.com/Checkmarx/kics/v2/pkg/parser/json"
	yamlParser "github.com/Checkmarx/kics/v2/pkg/parser/yaml"
)

func TestGetLineBySearchLine(t *testing.T) { //nolint
	type args struct {
		pathComponents []string
		file           *model.FileMetadata
	}
	tests := []struct {
		name    string
		args    args
		want    int
		wantErr bool
	}{
		{ //nolint
			name: "test simple search line",
			args: args{
				pathComponents: []string{"father", "son", "grandson"},
				file: &model.FileMetadata{
					LineInfoDocument: map[string]interface{}{
						"_kics_lines": map[string]interface{}{
							"_kics__default": map[string]interface{}{
								"_kics_line": 0,
							},
							"_kics_father": map[string]interface{}{
								"_kics_line": 3,
							},
						},
						"father": map[string]interface{}{
							"_kics_lines": map[string]interface{}{
								"_kics__default": map[string]interface{}{
									"_kics_line": 3,
								},
								"_kics_son": map[string]interface{}{
									"_kics_line": 4,
								},
							},
							"son": map[string]interface{}{
								"_kics_lines": map[string]interface{}{
									"_kics__default": map[string]interface{}{
										"_kics_line": 4,
									},
									"_kics_grandson": map[string]interface{}{
										"_kics_line": 5,
									},
								},
								"grandson": "value",
							},
						},
					},
				},
			},
			want:    5,
			wantErr: false,
		},
		{
			name: "test with similar array elements",
			args: args{
				pathComponents: []string{"father", "1", "son"},
				file: &model.FileMetadata{
					LineInfoDocument: map[string]interface{}{
						"_kics_lines": map[string]interface{}{
							"_kics__default": map[string]interface{}{
								"_kics_line": 0,
							},
							"_kics_father": map[string]interface{}{
								"_kics_arr": []interface{}{
									map[string]interface{}{
										"_kics__default": map[string]interface{}{
											"_kics_line": 2,
										}, "_kics_son": map[string]interface{}{
											"_kics_line": 4,
										},
									},
									map[string]interface{}{
										"_kics__default": map[string]interface{}{
											"_kics_line": 2,
										},
										"_kics_son": map[string]interface{}{
											"_kics_line": 7,
										},
									},
									map[string]interface{}{
										"_kics__default": map[string]interface{}{
											"_kics_line": 2,
										},
										"_kics_son": map[string]interface{}{
											"_kics_line": 10,
										},
									},
								},
								"_kics_line": 2,
							},
						},
						"father": []interface{}{
							map[string]interface{}{
								"son": "son_1",
							},
							map[string]interface{}{
								"son": "son_2",
							},
							map[string]interface{}{
								"son": "son_3",
							},
						},
					},
				},
			},
			want:    7,
			wantErr: false,
		},
		{ //nolint
			name: "test with dots on keys",
			args: args{
				pathComponents: []string{"father", "son.name", "grandson"},
				file: &model.FileMetadata{
					LineInfoDocument: map[string]interface{}{
						"_kics_lines": map[string]interface{}{
							"_kics__default": map[string]interface{}{
								"_kics_line": 0,
							},
							"_kics_father": map[string]interface{}{
								"_kics_line": 2,
							},
						},
						"father": map[string]interface{}{
							"_kics_lines": map[string]interface{}{
								"_kics__default": map[string]interface{}{
									"_kics_line": 2,
								},
								"_kics_son.name": map[string]interface{}{
									"_kics_line": 3,
								},
							},
							"son.name": map[string]interface{}{
								"_kics_lines": map[string]interface{}{
									"_kics__default": map[string]interface{}{
										"_kics_line": 3,
									},
									"_kics_grandson": map[string]interface{}{
										"_kics_line": 4,
									},
								},
								"grandson": "value",
							},
						},
					},
				},
			},
			want:    4,
			wantErr: false,
		},
		{ //nolint
			name: "test number issue with key",
			args: args{
				pathComponents: []string{"father", "1", "grandson"},
				file: &model.FileMetadata{
					LineInfoDocument: map[string]interface{}{
						"_kics_lines": map[string]interface{}{
							"_kics__default": map[string]interface{}{
								"_kics_line": 0,
							},
							"_kics_father": map[string]interface{}{
								"_kics_line": 2,
							},
						},
						"father": map[string]interface{}{
							"_kics_lines": map[string]interface{}{
								"_kics__default": map[string]interface{}{
									"_kics_line": 2,
								},
								"_kics_son.name": map[string]interface{}{
									"_kics_line": 3,
								},
							},
							"1": map[string]interface{}{
								"_kics_lines": map[string]interface{}{
									"_kics__default": map[string]interface{}{
										"_kics_line": 3,
									},
									"_kics_grandson": map[string]interface{}{
										"_kics_line": 4,
									},
								},
								"grandson": "value",
							},
						},
					},
				},
			},
			want:    4,
			wantErr: false,
		},
		{
			name: "test number issue with array",
			args: args{
				pathComponents: []string{"father", "son", "3"},
				file: &model.FileMetadata{
					LineInfoDocument: map[string]interface{}{
						"_kics_lines": map[string]interface{}{
							"_kics__default": map[string]interface{}{
								"_kics_line": 0,
							},
							"_kics_father": map[string]interface{}{
								"_kics_line": 2,
							},
						},
						"father": map[string]interface{}{
							"_kics_lines": map[string]interface{}{
								"_kics__default": map[string]interface{}{
									"_kics_line": 2,
								},
								"_kics_son": map[string]interface{}{
									"_kics_arr": []interface{}{
										map[string]interface{}{
											"_kics__default": map[string]interface{}{
												"_kics_line": 4,
											},
										}, map[string]interface{}{
											"_kics__default": map[string]interface{}{
												"_kics_line": 5,
											},
										}, map[string]interface{}{
											"_kics__default": map[string]interface{}{
												"_kics_line": 6,
											},
										}, map[string]interface{}{
											"_kics__default": map[string]interface{}{
												"_kics_line": 7,
											},
										},
									},
									"_kics_line": 3,
								},
							},
							"son": []interface{}{
								1,
								2,
								3,
								0,
							},
						},
					},
				},
			},
			want:    7,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got, err := GetLineBySearchLine(tt.args.pathComponents, tt.args.file, false)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetLineBySearchLine() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetLineBySearchLine() = %v, want %v", got, tt.want)
			}
		})
	}
}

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
