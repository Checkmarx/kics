//go:build unix

package analyzer

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/stretchr/testify/require"
)

func TestAnalyzeSkipsNamedPipes(t *testing.T) {
	dir := t.TempDir()
	pipePath := filepath.Join(dir, "pipe")
	require.NoError(t, syscall.Mkfifo(pipePath, 0o600))

	dockerfilePath := filepath.Join(dir, "Dockerfile")
	require.NoError(t, os.WriteFile(dockerfilePath, []byte("FROM alpine:3.20\nUSER nobody\n"), 0o600))

	type result struct {
		paths model.AnalyzedPaths
		err   error
	}
	done := make(chan result, 1)
	go func() {
		got, err := Analyze(&Analyzer{
			Paths:        []string{dir},
			Types:        []string{""},
			ExcludeTypes: []string{""},
			Exc:          []string{""},
			MaxFileSize:  -1,
		})
		done <- result{paths: got, err: err}
	}()

	select {
	case got := <-done:
		require.NoError(t, got.err)
		require.Equal(t, []string{"dockerfile"}, got.paths.Types)
		require.NotContains(t, got.paths.Exc, pipePath)
		require.Equal(t, 2, got.paths.ExpectedLOC)
	case <-time.After(15 * time.Second):
		t.Fatal("Analyze blocked on a named pipe")
	}
}
