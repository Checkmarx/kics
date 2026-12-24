package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Checkmarx/kics/v2/pkg/model"
	reportModel "github.com/Checkmarx/kics/v2/pkg/report/model"
	"github.com/Checkmarx/kics/v2/test"
	"github.com/stretchr/testify/require"
)

type reportTestCase struct {
	caseTest       jsonCaseTest
	expectedResult model.Summary
}

type sarifReport struct {
	basePath     string                 `json:"-"`
	Schema       string                 `json:"$schema"`
	SarifVersion string                 `json:"version"`
	Runs         []reportModel.SarifRun `json:"runs"`
}

var sarifTests = []reportTestCase{
	{
		caseTest: jsonCaseTest{
			summary:  test.SummaryMock,
			path:     "./testdir",
			filename: "testout",
		},
		expectedResult: test.SummaryMock,
	},
	{
		caseTest: jsonCaseTest{
			summary:  test.SummaryMockCritical,
			path:     "./testdir",
			filename: "testout2",
		},
		expectedResult: test.SummaryMockCritical,
	},
}

// TestPrintSarifReport tests the functions [PrintSarifReport()] and all the methods called by them
func TestPrintSarifReport(t *testing.T) {
	for idx, test := range sarifTests {
		t.Run(fmt.Sprintf("Sarif File test case %d", idx), func(t *testing.T) {
			if err := os.MkdirAll(test.caseTest.path, os.ModePerm); err != nil {
				t.Fatal(err)
			}
			err := PrintSarifReport(test.caseTest.path, test.caseTest.filename, test.caseTest.summary)
			checkFileExists(t, err, &test, "sarif")
			jsonResult, err := os.ReadFile(filepath.Join(test.caseTest.path, test.caseTest.filename+".sarif"))
			require.NoError(t, err)
			var resultSarif sarifReport
			err = json.Unmarshal(jsonResult, &resultSarif)
			require.NoError(t, err)
			require.Equal(t, "", resultSarif.basePath)
			require.Equal(t, "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/master/Schemata/sarif-schema-2.1.0.json", resultSarif.Schema)
			require.Equal(t, "2.1.0", resultSarif.SarifVersion)
			require.Len(t, resultSarif.Runs, len(test.expectedResult.Queries))
			os.RemoveAll(test.caseTest.path)
		})
	}
}

func checkFileExists(t *testing.T, err error, tc *reportTestCase, extension string) {
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(tc.caseTest.path, tc.caseTest.filename+fmt.Sprintf(".%s", extension)))
}

func TestPrintSarifReportResolvesSharedCWEReferences(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	summary := model.Summary{
		Queries: model.QueryResultSlice{
			{QueryID: "first", QueryName: "First rule", CWE: "798", Files: []model.VulnerableFile{{FileName: "one.tf", Line: 5}}},
			{QueryID: "second", QueryName: "Second rule", CWE: "798", Files: []model.VulnerableFile{{FileName: "two.tf", Line: 8}}},
			{QueryID: "other", QueryName: "Other", CWE: "285", Files: []model.VulnerableFile{{FileName: "three.tf", Line: 13}}},
			{QueryID: "unclassified", QueryName: "Unclassified", Files: []model.VulnerableFile{{FileName: "four.tf", Line: 3}}},
		},
	}
	require.NoError(t, PrintSarifReport(dir, "results", summary))
	content, err := os.ReadFile(filepath.Join(dir, "results.sarif"))
	require.NoError(t, err)
	var result sarifReport
	require.NoError(t, json.Unmarshal(content, &result))
	require.Len(t, result.Runs, 1)
	run := result.Runs[0]
	require.Len(t, run.Results, 4)
	require.Len(t, run.Taxonomies, 2)
	require.Equal(t, "CWE", run.Taxonomies[1].TaxonomyName)
	taxa := run.Taxonomies[1].TaxonomyDefinitions
	require.Len(t, taxa, 2)
	references := make(map[string]string, len(taxa))
	for _, entry := range taxa {
		require.NotEmpty(t, entry.DefinitionGUID)
		references[entry.DefinitionID] = entry.DefinitionGUID
	}
	require.Contains(t, references, "798")
	require.Contains(t, references, "285")
	require.NotEqual(t, references["798"], references["285"])
	require.Len(t, run.Tool.Driver.Rules, len(summary.Queries))
	for index, rule := range run.Tool.Driver.Rules {
		cweID := summary.Queries[index].CWE
		if cweID == "" {
			require.Len(t, rule.Relationships, 1)
			continue
		}
		require.Len(t, rule.Relationships, 2)
		target := rule.Relationships[1].Relationship
		require.Equal(t, cweID, target.ReferenceID)
		require.Equal(t, references[cweID], target.ReferenceGUID, rule.RuleID)
	}
}
