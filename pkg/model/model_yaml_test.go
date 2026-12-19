package model

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type args struct {
	value *yaml.Node
}

func TestDocumentYAMLFloatScalars(t *testing.T) {
	content := []byte(`
defaults: &version 1.20
booleans: [TRUE, FALSE, True, False, 'TRUE', yes, !!bool TRUE]
integers: [8, -3, 0x10]
nulls: [null, ~, '', !!str null]
jobs:
  build:
    steps:
      - uses: actions/setup-go@v5
        with:
          go-version: *version
          quoted-version: '1.20'
          explicit-string: !!str 1.20
          explicit-float: !<tag:yaml.org,2002:float> 7
          samples: [1e2, -2.75, 1_000.50, .inf, -.inf, .NaN, 08, 18446744073709551616, 8, true, null]
`)

	var doc Document
	require.NoError(t, yaml.Unmarshal(content, &doc))
	jobs := doc["jobs"].(map[string]interface{})
	build := jobs["build"].(map[string]interface{})
	steps := build["steps"].([]interface{})
	inputs := steps[0].(map[string]interface{})["with"].(map[string]interface{})
	require.Equal(t, 1.2, doc["defaults"])
	require.Equal(t, []interface{}{true, false, true, false, "TRUE", "yes", true}, doc["booleans"])
	require.Equal(t, []interface{}{8.0, -3.0, 16.0}, doc["integers"])
	require.Equal(t, []interface{}{nil, nil, "", "null"}, doc["nulls"])
	require.Equal(t, 1.2, inputs["go-version"])
	require.Equal(t, "1.20", inputs["quoted-version"])
	require.Equal(t, "1.20", inputs["explicit-string"])
	require.Equal(t, 7.0, inputs["explicit-float"])
	require.Equal(t, []interface{}{
		100.0, -2.75, 1000.5, ".inf", "-.inf", ".NaN", "08", "18446744073709551616", 8.0, true, nil,
	}, inputs["samples"])

	payload, err := json.Marshal(doc)
	require.NoError(t, err)
	require.Contains(t, string(payload), `"go-version":1.2`)
	require.Contains(t, string(payload), `"quoted-version":"1.20"`)
}

/*
=============== TEST CASES ===================
===================#1=========================
key: false
key_object:
	null_object: null
	int_object: 24
	seq_object:
		- key_seq: key_val
	  	key_seq_2: key_val_2
		- second_key: second_val
      	second_key_2: second_val_2

===================#2=========================

- name: ansible
ansible_object:
name: object
- name: ansible_2
ansible_object_2:
name: object_2

===================#3=========================

array:
	- case1
	- case2
	- case3

=============== TEST CASES ===================
*/

func TestDocument_UnmarshalYAML(t *testing.T) {
	var tests = []struct {
		name    string
		m       *Document
		args    args
		wantErr bool
		want    string
	}{
		{
			name: "test simple unmarshal",
			args: args{
				value: &yaml.Node{
					Kind: yaml.MappingNode,
					Content: []*yaml.Node{
						{
							Kind:  yaml.ScalarNode,
							Value: "key",
							Line:  1,
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "false",
							Tag:   "!!bool",
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "key_object",
							Line:  2,
						},
						{
							Kind: yaml.MappingNode,
							Content: []*yaml.Node{
								{
									Kind:  yaml.ScalarNode,
									Value: "null_object",
									Line:  3,
								},
								{
									Kind: yaml.ScalarNode,
									Tag:  "!!null",
								},
								{
									Kind:  yaml.ScalarNode,
									Value: "int_object",
									Line:  4,
								},
								{
									Kind:  yaml.ScalarNode,
									Tag:   "!!int",
									Value: "24",
								},
								{
									Kind:  yaml.ScalarNode,
									Value: "seq_object",
									Line:  5,
								},
								{
									Kind: yaml.SequenceNode,
									Content: []*yaml.Node{
										{
											Kind: yaml.MappingNode,
											Content: []*yaml.Node{
												{
													Kind:  yaml.ScalarNode,
													Value: "key_seq",
													Line:  6,
												},
												{
													Kind:  yaml.ScalarNode,
													Value: "key_val",
													Tag:   " !!str",
												},
												{
													Kind:  yaml.ScalarNode,
													Value: "key_seq_2",
													Line:  7,
												},
												{
													Kind:  yaml.ScalarNode,
													Value: "key_val_2",
													Tag:   " !!str",
												},
											},
										},
										{
											Kind: yaml.MappingNode,
											Content: []*yaml.Node{
												{
													Kind:  yaml.ScalarNode,
													Value: "second_key",
													Line:  8,
												},
												{
													Kind:  yaml.ScalarNode,
													Value: "second_val",
													Tag:   " !!str",
												},
												{
													Kind:  yaml.ScalarNode,
													Value: "second_key_2",
													Line:  9,
												},
												{
													Kind:  yaml.ScalarNode,
													Value: "second_val_2",
													Tag:   " !!str",
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			m:       &Document{},
			wantErr: false,
			want: `{
			"_kics_lines": {
			  "_kics__default": {
				"_kics_line": 0
			  },
			  "_kics_key": {
				"_kics_line": 1
			  },
			  "_kics_key_object": {
				"_kics_line": 2
			  }
			},
			"key": false,
			"key_object": {
			  "_kics_lines": {
				"_kics__default": {
				  "_kics_line": 2
				},
				"_kics_int_object": {
				  "_kics_line": 4
				},
				"_kics_null_object": {
				  "_kics_line": 3
				},
				"_kics_seq_object": {
				  "_kics_arr": [
					{
					  "_kics__default": {
						"_kics_line": 6
					  },
					  "_kics_key_seq": {
						"_kics_line": 6
					  },
					  "_kics_key_seq_2": {
						"_kics_line": 7
					  }
					},
					{
					  "_kics__default": {
						"_kics_line": 8
					  },
					  "_kics_second_key": {
						"_kics_line": 8
					  },
					  "_kics_second_key_2": {
						"_kics_line": 9
					  }
					}
				  ],
				  "_kics_line": 5
				}
			  },
			  "int_object": 24,
			  "null_object": null,
			  "seq_object": [
				{
				  "key_seq": "key_val",
				  "key_seq_2": "key_val_2"
				},
				{
				  "second_key": "second_val",
				  "second_key_2": "second_val_2"
				}
			  ]
			}
		  }
		  `,
		},
		{
			name: "test playbooks yaml",
			m:    &Document{},
			args: args{
				value: &yaml.Node{
					Kind: yaml.SequenceNode,
					Content: []*yaml.Node{
						{
							Kind: yaml.MappingNode,
							Content: []*yaml.Node{
								{
									Kind:  yaml.ScalarNode,
									Line:  1,
									Value: "name",
								},
								{
									Kind:  yaml.ScalarNode,
									Value: "ansible",
								},
								{
									Kind:  yaml.ScalarNode,
									Value: "ansible_object",
									Line:  2,
								},
								{
									Kind: yaml.MappingNode,
									Content: []*yaml.Node{
										{
											Kind:  yaml.ScalarNode,
											Value: "name",
											Line:  3,
										},
										{
											Kind:  yaml.ScalarNode,
											Value: "object",
										},
									},
								},
							},
						},
						{
							Kind: yaml.MappingNode,
							Content: []*yaml.Node{
								{
									Kind:  yaml.ScalarNode,
									Line:  4,
									Value: "name",
								},
								{
									Kind:  yaml.ScalarNode,
									Value: "ansible_2",
								},
								{
									Kind:  yaml.ScalarNode,
									Value: "ansible_object_2",
									Line:  5,
								},
								{
									Kind: yaml.MappingNode,
									Content: []*yaml.Node{
										{
											Kind:  yaml.ScalarNode,
											Value: "name",
											Line:  6,
										},
										{
											Kind:  yaml.ScalarNode,
											Value: "object_2",
										},
									},
								},
							},
						},
					},
				},
			},
			wantErr: false,
			want: `{
			"_kics_lines": {
			  "_kics__default": {
				"_kics_arr": [
				  {
					"_kics__default": {
					  "_kics_line": 0
					},
					"_kics_ansible_object": {
					  "_kics_line": 2
					},
					"_kics_name": {
					  "_kics_line": 1
					}
				  },
				  {
					"_kics__default": {
					  "_kics_line": 0
					},
					"_kics_ansible_object_2": {
					  "_kics_line": 5
					},
					"_kics_name": {
					  "_kics_line": 4
					}
				  }
				],
				"_kics_line": 0
			  }
			},
			"playbooks": [
			  {
				"ansible_object": {
				  "_kics_lines": {
					"_kics__default": {
					  "_kics_line": 2
					},
					"_kics_name": {
					  "_kics_line": 3
					}
				  },
				  "name": "object"
				},
				"name": "ansible"
			  },
			  {
				"ansible_object_2": {
				  "_kics_lines": {
					"_kics__default": {
					  "_kics_line": 5
					},
					"_kics_name": {
					  "_kics_line": 6
					}
				  },
				  "name": "object_2"
				},
				"name": "ansible_2"
			  }
			]
		  }
		  `,
		},
		{
			name:    "test array scalar nodes",
			m:       &Document{},
			wantErr: false,
			args: args{
				value: &yaml.Node{
					Kind: yaml.MappingNode,
					Content: []*yaml.Node{
						{
							Kind:  yaml.ScalarNode,
							Value: "array",
							Line:  1,
						},
						{
							Kind: yaml.SequenceNode,
							Content: []*yaml.Node{
								{
									Kind:  yaml.ScalarNode,
									Tag:   "!!str",
									Value: "case1",
									Line:  2,
								},
								{
									Kind:  yaml.ScalarNode,
									Tag:   "!!str",
									Value: "case2",
									Line:  3,
								},
								{
									Kind:  yaml.ScalarNode,
									Tag:   "!!str",
									Value: "case3",
									Line:  4,
								},
							},
						},
					},
				},
			},
			want: `{
			"_kics_lines": {
			  "_kics__default": {
				"_kics_line": 0
			  },
			  "_kics_array": {
				"_kics_arr": [
				  {
					"_kics__default": {
					  "_kics_line": 2
					}
				  },
				  {
					"_kics__default": {
					  "_kics_line": 3
					}
				  },
				  {
					"_kics__default": {
					  "_kics_line": 4
					}
				  }
				],
				"_kics_line": 1
			  }
			},
			"array": [
			  "case1",
			  "case2",
			  "case3"
			]
		  }
		  `,
		},
		{
			name:    "test yaml alias node with merge key",
			m:       &Document{},
			wantErr: false,
			args: args{
				value: func() *yaml.Node {
					// Create the anchor node (defaults)
					defaultsNode := &yaml.Node{
						Kind:   yaml.MappingNode,
						Anchor: "default",
						Line:   1,
						Content: []*yaml.Node{
							{
								Kind:  yaml.ScalarNode,
								Value: "key1",
								Line:  2,
							},
							{
								Kind:  yaml.ScalarNode,
								Value: "value1",
								Tag:   "!!str",
							},
							{
								Kind:  yaml.ScalarNode,
								Value: "key2",
								Line:  3,
							},
							{
								Kind:  yaml.ScalarNode,
								Value: "value2",
								Tag:   "!!str",
							},
						},
					}

					// Create the root node
					return &yaml.Node{
						Kind: yaml.MappingNode,
						Content: []*yaml.Node{
							{
								Kind:  yaml.ScalarNode,
								Value: "defaults",
								Line:  1,
							},
							defaultsNode,
							{
								Kind:  yaml.ScalarNode,
								Value: "merged",
								Line:  4,
							},
							{
								Kind: yaml.MappingNode,
								Content: []*yaml.Node{
									{
										Kind:  yaml.ScalarNode,
										Value: "<<",
										Line:  5,
									},
									{
										Kind:  yaml.AliasNode,
										Alias: defaultsNode,
										Line:  5,
									},
									{
										Kind:  yaml.ScalarNode,
										Value: "key3",
										Line:  6,
									},
									{
										Kind:  yaml.ScalarNode,
										Value: "value3",
										Tag:   "!!str",
									},
								},
							},
						},
					}
				}(),
			},
			want: `{
			"_kics_lines": {
			  "_kics__default": {
				"_kics_line": 0
			  },
			  "_kics_defaults": {
				"_kics_line": 1
			  },
			  "_kics_merged": {
				"_kics_line": 4
			  }
			},
			"defaults": {
			  "_kics_lines": {
				"_kics__default": {
				  "_kics_line": 1
				},
				"_kics_key1": {
				  "_kics_line": 2
				},
				"_kics_key2": {
				  "_kics_line": 3
				}
			  },
			  "key1": "value1",
			  "key2": "value2"
			},
			"merged": {
			  "_kics_lines": {
				"_kics__default": {
				  "_kics_line": 4
				},
				"_kics_key1": {
				  "_kics_line": 2
				},
				"_kics_key2": {
				  "_kics_line": 3
				},
				"_kics_key3": {
				  "_kics_line": 6
				}
			  },
			  "key1": "value1",
			  "key2": "value2",
			  "key3": "value3"
			}
		  }
		  `,
		},
		{
			name:    "test yaml regular alias node",
			m:       &Document{},
			wantErr: false,
			args: args{
				value: func() *yaml.Node {
					// Create the anchor node (defaults)
					defaultsNode := &yaml.Node{
						Kind:   yaml.MappingNode,
						Anchor: "default",
						Line:   1,
						Content: []*yaml.Node{
							{
								Kind:  yaml.ScalarNode,
								Value: "key1",
								Line:  2,
							},
							{
								Kind:  yaml.ScalarNode,
								Value: "value1",
								Tag:   "!!str",
							},
							{
								Kind:  yaml.ScalarNode,
								Value: "key2",
								Line:  3,
							},
							{
								Kind:  yaml.ScalarNode,
								Value: "value2",
								Tag:   "!!str",
							},
						},
					}

					// Create the root node
					return &yaml.Node{
						Kind: yaml.MappingNode,
						Content: []*yaml.Node{
							{
								Kind:  yaml.ScalarNode,
								Value: "defaults",
								Line:  1,
							},
							defaultsNode,
							{
								Kind:  yaml.ScalarNode,
								Value: "referenced",
								Line:  4,
							},
							{
								Kind:  yaml.AliasNode,
								Alias: defaultsNode,
								Line:  4,
							},
						},
					}
				}(),
			},
			want: `{
			"_kics_lines": {
			  "_kics__default": {
				"_kics_line": 0
			  },
			  "_kics_defaults": {
				"_kics_line": 1
			  },
			  "_kics_referenced": {
				"_kics_line": 4
			  }
			},
			"defaults": {
			  "_kics_lines": {
				"_kics__default": {
				  "_kics_line": 1
				},
				"_kics_key1": {
				  "_kics_line": 2
				},
				"_kics_key2": {
				  "_kics_line": 3
				}
			  },
			  "key1": "value1",
			  "key2": "value2"
			},
			"referenced": {
			  "_kics_lines": {
				"_kics__default": {
				  "_kics_line": 4
				},
				"_kics_key1": {
				  "_kics_line": 2
				},
				"_kics_key2": {
				  "_kics_line": 3
				}
			  },
			  "key1": "value1",
			  "key2": "value2"
			}
		  }
		  `,
		},
		{
			name: "test different int types unmarshal",
			args: args{
				value: &yaml.Node{
					Kind: yaml.MappingNode,
					Content: []*yaml.Node{
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  1,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "24",
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  2,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "0b11000", // 24 in binary
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  3,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "0o30", // 24 in octal
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  4,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "030", // 24 in octal in YAML 1.1 or older syntax
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  5,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "0x18", // 24 in hexadecimal
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  6,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "24e0", // exponential 24
						},
						{
							Kind:  yaml.ScalarNode,
							Value: "int_object",
							Line:  7,
						},
						{
							Kind:  yaml.ScalarNode,
							Tag:   "!!int",
							Value: "7_000_000_000",
						},
					},
				},
			},
			m:       &Document{},
			wantErr: false,
			want: `{
				"_kics_lines": {
				  "_kics__default": {
					"_kics_line": 0
				  },
				  "_kics_int_object": {
					"_kics_line": 1
				  },
				  "_kics_int_object": {
					"_kics_line": 2
				  },
				  "_kics_int_object": {
					"_kics_line": 3
				  },
				  "_kics_int_object": {
					"_kics_line": 4
				  },
				  "_kics_int_object": {
					"_kics_line": 5
				  },
				  "_kics_int_object": {
					"_kics_line": 6
				  },
				  "_kics_int_object": {
					"_kics_line": 7
				  }
				},
				"int_object": 24,
				"int_object": 24,
				"int_object": 24,
				"int_object": 24,
				"int_object": 24,
				"int_object": 24,
				"int_object": 7000000000
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.UnmarshalYAML(tt.args.value); (err != nil) != tt.wantErr {
				t.Errorf("Document.UnmarshalYAML() error = %v, wantErr %v", err, tt.wantErr)
			}
			compareJSONLine(t, tt.m, tt.want)
		})
	}
}

func compareJSONLine(t *testing.T, test1 interface{}, test2 string) {
	stringefiedJSON, err := json.Marshal(&test1)
	require.NoError(t, err)
	require.JSONEq(t, test2, string(stringefiedJSON))
}

func Test_GetIgnoreLines(t *testing.T) {
	tests := []struct {
		name string
		file *FileMetadata
		want []int
	}{
		{
			name: "test get ignore lines",
			file: &FileMetadata{
				FilePath:    "sample.yaml",
				LinesIgnore: []int{53, 54},
				OriginalData: `- name: Playbook to Create users and Projects in Openstack
  hosts: localhost
  collections:
    - openstack.cloud
  tasks:
    - name: "Ensure Projects are as defined"
      include: subroutines/openstack_per_project_actions.yaml
    - name: "Create Users in Openstack"
      openstack.cloud.identity_user:
        state: present
        name: "{{ add_user.name }}"
        password: "{{ all_openstack_default_pass }}"
        email: "{{ add_user.email }}"
        # kics-scan ignore-line
        update_password: on_create
        default_project: "{{ add_user.orgunit }}"
        domain: default
      loop: "{{ users_present }}"
      loop_control:
        loop_var: add_user
    - name: Basic AMI Creation2
      amazon.aws.ec2_ami:
        instance_id: i-xxxxxx
        device_mapping:
          device_name: /dev/sda
        wait: yes
        name: newtest
        tags:
          Name: newtest
          Service: TestService`,
			},
			want: []int{14, 15},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetIgnoreLines(tt.file)
			require.Equal(t, got, tt.want)
		})
	}
}

func TestDocument_UnmarshalYAML_Booleans(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want interface{}
	}{
		{name: "lowercase true", yaml: "key: true", want: true},
		{name: "capitalized true", yaml: "key: True", want: true},
		{name: "uppercase true", yaml: "key: TRUE", want: true},
		{name: "lowercase false", yaml: "key: false", want: false},
		{name: "capitalized false", yaml: "key: False", want: false},
		{name: "uppercase false", yaml: "key: FALSE", want: false},
		{name: "explicit bool tag true", yaml: "key: !!bool true", want: true},
		{name: "explicit bool tag yes keeps raw string", yaml: "key: !!bool yes", want: "yes"},
		{name: "explicit bool tag off keeps raw string", yaml: "key: !!bool off", want: "off"},
		{name: "unquoted yes stays a string", yaml: "key: yes", want: "yes"},
		{name: "quoted true stays a string", yaml: `key: "true"`, want: "true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Document{}
			require.NoError(t, yaml.Unmarshal([]byte(tt.yaml), &doc))
			require.Equal(t, tt.want, doc["key"])
		})
	}
}
