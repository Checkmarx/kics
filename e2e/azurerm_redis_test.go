package e2e

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Checkmarx/kics/v2/e2e/utils"
	"github.com/Checkmarx/kics/v2/pkg/model"
)

func Test_E2E_AzureRMRedis(t *testing.T) {
	binary := utils.GetKICSLocalBin()
	if _, err := os.Stat(binary); os.IsNotExist(err) || testing.Short() {
		t.Skip("native KICS executable unavailable for AzureRM Redis test")
	}
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("NO_PROXY", "")

	const redisTLS = "e22e5620-3679-418e-bb74-c9f71731ab0f"
	dest := t.TempDir()
	cmd := exec.CommandContext(t.Context(), binary, "scan",
		"--path", filepath.Join("fixtures", "samples", "azurerm_redis"),
		"--output-path", dest, "--no-progress", "--no-color",
		"--disable-secrets", "--ignore-on-exit", "results",
		"--include-queries", redisTLS,
		"--queries-path", filepath.Join("..", "assets", "queries"),
		"--libraries-path", filepath.Join("..", "assets", "libraries"))
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
	raw, err := os.ReadFile(filepath.Join(dest, "results.json"))
	require.NoError(t, err)
	var report model.Summary
	require.NoError(t, json.Unmarshal(raw, &report))
	require.Zero(t, report.FailedToExecuteQueries)
	require.Zero(t, report.FailedToScanFiles)
	require.Equal(t, 3, report.ParsedFiles)

	type finding struct {
		query, path, resource string
		line                  int
	}
	var findings []finding
	for _, query := range report.Queries {
		for _, file := range query.Files {
			path := filepath.ToSlash(filepath.Join(filepath.Base(filepath.Dir(file.FileName)), filepath.Base(file.FileName)))
			findings = append(findings, finding{query.QueryID, path, file.ResourceName, file.Line})
		}
	}
	require.ElementsMatch(t, []finding{
		{redisTLS, "legacy/main.tf", "legacy-redis", 1},
		{redisTLS, "current/main.tf", "current-weak", 7},
	}, findings)
}
