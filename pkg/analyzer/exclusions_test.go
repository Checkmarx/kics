package analyzer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	ignore "github.com/sabhiram/go-gitignore"
	"github.com/stretchr/testify/require"
)

func TestAnalyzerCollectFilesWithRecursiveExclusions(t *testing.T) {
	root := t.TempDir()
	scanDir := filepath.Join(root, "module", "nested")
	require.NoError(t, os.MkdirAll(scanDir, 0o700))

	kept := filepath.Join(scanDir, "kept.tf")
	recursive := filepath.Join(scanDir, "excluded-recursive.tf")
	exact := filepath.Join(root, "excluded-exact.tf")
	config := filepath.Join(root, "pnpm-lock.yaml")
	gitIgnored := filepath.Join(scanDir, "ignored-by-git.tf")
	oversize := filepath.Join(scanDir, "oversize.tf")
	for _, path := range []string{kept, recursive, exact, config, gitIgnored} {
		require.NoError(t, os.WriteFile(path, nil, 0o600))
	}

	require.NoError(t, os.WriteFile(oversize, []byte("nonempty"), 0o600))

	a := Analyzer{
		Paths:       []string{root},
		Exc:         []string{filepath.Join(root, "**", "excluded-recursive.tf"), exact},
		MaxFileSize: 0,
	}
	gitIgnore := ignore.CompileIgnoreLines("ignored-by-git.tf")
	files, ignored, configs, err := a.collectFiles(true, gitIgnore)
	require.NoError(t, err)
	require.Equal(t, []fileExtInfo{{path: kept, ext: ".tf"}}, files)
	require.ElementsMatch(t, []string{gitIgnored, oversize}, ignored)
	require.Contains(t, a.Exc, gitIgnored)
	require.Contains(t, a.Exc, oversize)
	require.Equal(t, []string{config}, configs)
	require.Contains(t, a.Exc, config)
}

func TestAnalyzerChecksPossibleRecursiveExclusionsWithGlobResolver(t *testing.T) {
	root := t.TempDir()
	kept := filepath.Join(root, "nested", "keep.tf")
	matchingFile := filepath.Join(root, "nested", "skip-file.tf")
	matchingDirChild := filepath.Join(root, "skip-dir", "keep.tf")
	for _, path := range []string{kept, matchingFile, matchingDirChild} {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, nil, 0o600))
	}

	pattern := filepath.Join(root, "**", "skip-*")
	require.False(t, couldMatchRecursiveExclusion(kept, pattern))
	require.True(t, couldMatchRecursiveExclusion(matchingFile, pattern))
	require.True(t, couldMatchRecursiveExclusion(matchingDirChild, pattern))
	require.False(t, couldMatchRecursiveExclusion(filepath.Join(root+"-other", "skip-file.tf"), pattern))

	for _, expression := range []string{
		filepath.Join(root, "**", "skip-dir", "*.tf"),
		filepath.Join(root, "**", "["),
		filepath.Join(root, "nest*", "**", "skip-*"),
	} {
		require.True(t, couldMatchRecursiveExclusion(kept, expression), expression)
	}
	a := Analyzer{Paths: []string{root}, Exc: []string{pattern}, MaxFileSize: -1}
	files, _, _, err := a.collectFiles(false, nil)
	require.NoError(t, err)
	require.Equal(t, []fileExtInfo{{path: kept, ext: ".tf"}}, files)
}

func BenchmarkAnalyzerCollectFilesWithRecursiveExclusions(b *testing.B) {
	root := b.TempDir()
	const groups = 20
	const filesPerGroup = 50
	for group := range groups {
		dir := filepath.Join(root, fmt.Sprint(group), "nested")
		require.NoError(b, os.MkdirAll(dir, 0o700))
		for file := range filesPerGroup {
			path := filepath.Join(dir, fmt.Sprintf("example-%02d.tf", file))
			require.NoError(b, os.WriteFile(path, nil, 0o600))
		}
	}
	paths := []string{root}
	exclude := []string{
		filepath.Join(root, "**", "example-1*.tf"),
		filepath.Join(root, "**", "example-3*.tf"),
	}

	b.ResetTimer()
	for range b.N {
		a := Analyzer{Paths: paths, Exc: exclude}
		files, _, _, err := a.collectFiles(false, nil)
		if err != nil || len(files) != groups*(filesPerGroup-20) {
			b.Fatalf("unexpected result: %d files, error %v", len(files), err)
		}
	}
}

func TestAnalyzerLeavesUnreachedExclusionsUnexpanded(t *testing.T) {
	root := t.TempDir()
	exact := filepath.Join(root, "excluded.tf")
	require.NoError(t, os.WriteFile(exact, nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "unsupported.txt"), nil, 0o600))

	var logs bytes.Buffer
	previous := log.Logger
	log.Logger = zerolog.New(&logs)
	t.Cleanup(func() { log.Logger = previous })

	a := Analyzer{
		Paths: []string{root}, Exc: []string{exact, filepath.Join(root, "**", "[")}, MaxFileSize: -1,
	}
	files, _, _, err := a.collectFiles(false, nil)
	require.NoError(t, err)
	require.Empty(t, files)
	require.NotContains(t, logs.String(), "failed to get exclude path ")
}

type testCollectionWriteHook struct {
	start []byte
	run   func()
	did   bool
}

func (h *testCollectionWriteHook) Write(p []byte) (int, error) {
	if !h.did && bytes.Contains(p, h.start) {
		h.did = true
		h.run()
	}
	return len(p), nil
}

func TestAnalyzerExcludesMatchingFileCreatedDuringCollection(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "a-first")
	later := filepath.Join(root, "z-later")
	require.NoError(t, os.Mkdir(first, 0o700))
	require.NoError(t, os.Mkdir(later, 0o700))

	trigger := filepath.Join(first, "skip-first.tf")
	require.NoError(t, os.WriteFile(trigger, nil, 0o600))
	excluded := filepath.Join(later, "skip-late.tf")
	kept := filepath.Join(later, "keep-late.tf")

	// The first exclusion is logged after the first file has been excluded and before
	// filepath.Walk reads the children of the lexically later directory.
	writer := &testCollectionWriteHook{
		start: []byte("Excluded file " + trigger + " from analyzer"),
		run: func() {
			require.NoError(t, os.WriteFile(excluded, nil, 0o600))
			require.NoError(t, os.WriteFile(kept, nil, 0o600))
		},
	}
	previous := log.Logger
	log.Logger = zerolog.New(writer)
	t.Cleanup(func() { log.Logger = previous })

	a := Analyzer{
		Paths: []string{root}, Exc: []string{filepath.Join(root, "**", "skip-*.tf")}, MaxFileSize: -1,
	}
	files, _, _, err := a.collectFiles(false, nil)
	require.NoError(t, err)
	require.True(t, writer.did, "the files must be added during the collection")
	var names []string
	for _, file := range files {
		names = append(names, filepath.Base(file.path))
	}
	t.Logf("Files selected during the same collection: %v", names)
	require.Equal(t, []string{"keep-late.tf"}, names)
}
