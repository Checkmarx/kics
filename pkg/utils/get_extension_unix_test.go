//go:build unix

package utils

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetExtensionRejectsNamedPipes(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
	}{
		{
			name:     "named pipe without extension",
			fileName: "pipe",
		},
		{
			name:     "named pipe named like a Dockerfile",
			fileName: "Dockerfile",
		},
		{
			name:     "named pipe with a supported extension",
			fileName: "config.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.fileName)
			require.NoError(t, syscall.Mkfifo(path, 0o600))

			type result struct {
				ext string
				err error
			}
			done := make(chan result, 1)
			go func() {
				ext, err := GetExtension(path)
				done <- result{ext: ext, err: err}
			}()

			select {
			case got := <-done:
				require.Empty(t, got.ext)
				require.ErrorContains(t, got.err, "not a regular file")
			case <-time.After(10 * time.Second):
				t.Fatal("GetExtension blocked while opening a named pipe")
			}
		})
	}
}
