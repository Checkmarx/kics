package test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Checkmarx/kics/v2/internal/constants"
	"github.com/Checkmarx/kics/v2/internal/tracker"
	"github.com/Checkmarx/kics/v2/pkg/analyzer"
	"github.com/Checkmarx/kics/v2/pkg/engine"
	"github.com/Checkmarx/kics/v2/pkg/engine/mock"
	"github.com/Checkmarx/kics/v2/pkg/engine/source"
	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/Checkmarx/kics/v2/pkg/progress"
	"github.com/golang/mock/gomock"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

func runUnpinnedActionsQuery(t *testing.T, queryDir string, files []string) []model.Vulnerability {
	t.Helper()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	queriesSource := mock.NewMockQueriesSource(ctrl)
	queriesSource.EXPECT().GetQueries(getQueryFilter()).
		DoAndReturn(func(interface{}) ([]model.QueryMetadata, error) {
			q, err := source.ReadQuery(queryDir)
			require.NoError(t, err)
			return []model.QueryMetadata{q}, nil
		})
	queriesSource.EXPECT().GetQueryLibrary("common").
		DoAndReturn(func(string) (source.RegoLibraries, error) {
			return readLibrary("common")
		})
	queriesSource.EXPECT().GetQueryLibrary("cicd").
		DoAndReturn(func(string) (source.RegoLibraries, error) {
			return readLibrary("cicd")
		})

	inspector, err := engine.NewInspector(ctx,
		queriesSource,
		engine.DefaultVulnerabilityBuilder,
		&tracker.CITracker{},
		&source.QueryInspectorParameters{
			IncludeQueries: source.IncludeQueries{ByIDs: []string{}},
			ExcludeQueries: source.ExcludeQueries{ByIDs: []string{}, ByCategories: []string{}},
			InputDataPath:  "",
		},
		map[string]bool{}, 60, false, true, 1, true)
	require.NoError(t, err)

	wg := &sync.WaitGroup{}
	currentQuery := make(chan int64)
	proBarBuilder := progress.InitializePbBuilder(true, true, true)
	platforms := MapToStringSlice(constants.AvailablePlatforms)
	progressBar := proBarBuilder.BuildCounter("Executing queries: ", inspector.LenQueriesByPlat(platforms), wg, currentQuery)
	go progressBar.Start()
	wg.Add(1)

	vulns, err := inspector.Inspect(ctx, scanID, getFileMetadatas(t, files), []string{filepath.Dir(files[0])}, platforms, currentQuery)
	go func() {
		defer close(currentQuery)
		wg.Wait()
	}()
	require.NoError(t, err)
	return vulns
}

func TestUnpinnedActionsLockEndToEnd(t *testing.T) {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: io.Discard})
	queryDir := filepath.FromSlash("../assets/queries/cicd/github/unpinned_actions_full_length_commit_sha")

	t.Run("workflow_locked_in_actions_lock_passes", func(t *testing.T) {
		dir := t.TempDir()
		wfDir := filepath.Join(dir, ".github", "workflows")
		require.NoError(t, os.MkdirAll(wfDir, 0o755))

		wfPath := filepath.Join(wfDir, "ci.yml")
		lockPath := filepath.Join(wfDir, "actions.lock")
		require.NoError(t, os.WriteFile(wfPath, []byte(`name: ci
on: push
jobs:
  login:
    runs-on: ubuntu-latest
    steps:
      - uses: docker/login-action@v4.8.0
`), 0o600))
		require.NoError(t, os.WriteFile(lockPath, []byte(`version: 'v0.0.3'
workflows:
  '.github/workflows/ci.yml':
    - 'docker/login-action@v4.8.0'
dependencies:
  'docker/login-action@v4.8.0':
    ref: 'v4.8.0'
    commit: 'sha1-8aa5831fb8d48d8f765947ddde61ae58019f550a'
`), 0o600))

		res, err := analyzer.Analyze(&analyzer.Analyzer{
			Paths:        []string{dir},
			Types:        []string{""},
			ExcludeTypes: []string{""},
			Exc:          []string{""},
			MaxFileSize:  -1,
		})
		require.NoError(t, err)
		require.Equal(t, []string{"cicd"}, res.Types)
		require.Empty(t, res.Exc)

		vulns := runUnpinnedActionsQuery(t, queryDir, []string{wfPath, lockPath})
		require.Empty(t, vulns)
	})

	t.Run("monorepo_lockfile_does_not_unlock_other_repo", func(t *testing.T) {
		dir := t.TempDir()
		wfDirA := filepath.Join(dir, "repo-a", ".github", "workflows")
		wfDirB := filepath.Join(dir, "repo-b", ".github", "workflows")
		require.NoError(t, os.MkdirAll(wfDirA, 0o755))
		require.NoError(t, os.MkdirAll(wfDirB, 0o755))

		wfA := filepath.Join(wfDirA, "ci.yml")
		lockA := filepath.Join(wfDirA, "actions.lock")
		wfB := filepath.Join(wfDirB, "ci.yml")

		wfBody := []byte(`name: ci
on: push
jobs:
  login:
    runs-on: ubuntu-latest
    steps:
      - uses: docker/login-action@v4.8.0
`)
		require.NoError(t, os.WriteFile(wfA, wfBody, 0o600))
		require.NoError(t, os.WriteFile(wfB, wfBody, 0o600))
		require.NoError(t, os.WriteFile(lockA, []byte(`version: 'v0.0.3'
workflows:
  '.github/workflows/ci.yml':
    - 'docker/login-action@v4.8.0'
dependencies:
  'docker/login-action@v4.8.0':
    ref: 'v4.8.0'
    commit: 'sha1-8aa5831fb8d48d8f765947ddde61ae58019f550a'
`), 0o600))

		vulns := runUnpinnedActionsQuery(t, queryDir, []string{wfA, lockA, wfB})
		require.Len(t, vulns, 1)
		require.Contains(t, vulns[0].FileName, filepath.Join("repo-b", ".github", "workflows", "ci.yml"))
	})

	t.Run("malformed_commit_in_actions_lock_still_flags", func(t *testing.T) {
		dir := t.TempDir()
		wfDir := filepath.Join(dir, ".github", "workflows")
		require.NoError(t, os.MkdirAll(wfDir, 0o755))

		wfPath := filepath.Join(wfDir, "ci.yml")
		lockPath := filepath.Join(wfDir, "actions.lock")
		require.NoError(t, os.WriteFile(wfPath, []byte(`name: ci
on: push
jobs:
  login:
    runs-on: ubuntu-latest
    steps:
      - uses: docker/login-action@v4.8.0
`), 0o600))
		require.NoError(t, os.WriteFile(lockPath, []byte(`version: 'v0.0.3'
workflows:
  '.github/workflows/ci.yml':
    - 'docker/login-action@v4.8.0'
dependencies:
  'docker/login-action@v4.8.0':
    ref: 'v4.8.0'
    commit: 'not-a-sha'
`), 0o600))

		vulns := runUnpinnedActionsQuery(t, queryDir, []string{wfPath, lockPath})
		require.Len(t, vulns, 1)
	})

	t.Run("sha256_commit_in_actions_lock_passes", func(t *testing.T) {
		dir := t.TempDir()
		wfDir := filepath.Join(dir, ".github", "workflows")
		require.NoError(t, os.MkdirAll(wfDir, 0o755))

		wfPath := filepath.Join(wfDir, "ci.yml")
		lockPath := filepath.Join(wfDir, "actions.lock")
		require.NoError(t, os.WriteFile(wfPath, []byte(`name: ci
on: push
jobs:
  login:
    runs-on: ubuntu-latest
    steps:
      - uses: docker/login-action@v4.8.0
`), 0o600))
		require.NoError(t, os.WriteFile(lockPath, []byte(`version: 'v0.0.3'
workflows:
  '.github/workflows/ci.yml':
    - 'docker/login-action@v4.8.0'
dependencies:
  'docker/login-action@v4.8.0':
    ref: 'v4.8.0'
    commit: 'sha256-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef'
`), 0o600))

		vulns := runUnpinnedActionsQuery(t, queryDir, []string{wfPath, lockPath})
		require.Empty(t, vulns)
	})
}
