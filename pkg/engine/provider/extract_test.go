package provider

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Checkmarx/kics/v2/test"
	"github.com/stretchr/testify/require"
)

func TestProvider_GetSources(t *testing.T) {
	if err := test.ChangeCurrentDir("kics"); err != nil {
		t.Fatal(err)
	}

	type args struct {
		source []string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
		want    string
	}{
		{
			name: "test_get_sources",
			args: args{
				source: []string{
					"test/fixtures/test_zip.zip",
				},
			},
			wantErr: false,
			want:    "test/fixtures/test_zip.zip",
		},
		{
			name: "test_get_local_sources",
			args: args{
				source: []string{
					"test/fixtures/all_auth_users_get_read_access",
				},
			},
			wantErr: false,
			want:    "test/fixtures/all_auth_users_get_read_access",
		},
		{
			name: "test_get_error",
			args: args{
				source: []string{
					"test/fixtures/tesstest",
				},
			},
			wantErr: true,
			want:    "",
		},
		{
			name: "test_get_insecure",
			args: args{
				source: []string{
					"test/fixtures/all_auth_users_get_read_access",
				},
			},
			wantErr: false,
			want:    "test/fixtures/all_auth_users_get_read_access",
		},
		{
			name: "test_get_encrypted_zip",
			args: args{
				source: []string{
					"test/fixtures/protected-AES-256.zip",
				},
			},
			wantErr: true,
			want:    "",
		},
		{
			name: "broken_sym_link",
			args: args{
				source: []string{
					"test/fixtures/link_test/broken_symlink",
				},
			},
			wantErr: false,
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetSources(tt.args.source)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetSources() = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				require.NotNil(t, got.Path)
				require.NotNil(t, got.ExtractionMap)
			}
		})
	}
}

func TestProvider_GetSourcesLiteralHash(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	for _, tc := range []struct {
		name   string
		source string
		file   string
	}{
		{name: "relative file", source: "example#file.tf", file: "example#file.tf"},
		{name: "absolute file", source: filepath.Join(dir, "a b%23#c.tf"), file: "a b%23#c.tf"},
		{name: "directory", source: "dir#one", file: filepath.Join("dir#one", "example.tf")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.file)
			content := []byte("# sample Terraform file\n")
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
			require.NoError(t, os.WriteFile(path, content, 0600))

			got, err := GetSources([]string{tc.source})
			require.NoError(t, err)
			require.Len(t, got.ExtractionMap, 1)
			for extracted, original := range got.ExtractionMap {
				t.Cleanup(func() {
					require.NoError(t, os.RemoveAll(filepath.Dir(extracted)))
				})
				require.Equal(t, tc.source, original.Path)
				require.True(t, original.LocalPath)
			}
			require.Len(t, got.Path, 1)
			scannedFile := got.Path[0]
			if tc.name == "directory" {
				scannedFile = filepath.Join(scannedFile, filepath.Base(path))
			}
			actual, err := os.ReadFile(scannedFile)
			require.NoError(t, err)
			require.Equal(t, content, actual)
		})
	}
}
