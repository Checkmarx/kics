package testcases

import "strings"

// E2E-CLI-137 checks that recursive exclusions still select the same scan files.
func init() { //nolint
	const root = "/path/e2e/fixtures/samples/recursive-exclusions"
	const reportName = "E2E_CLI_137_RECURSIVE_EXCLUSIONS"
	const logName = "E2E_CLI_137_RECURSIVE_EXCLUSIONS_LOG"
	const expectedMalformedGlobErrors = 4

	Tests = append(Tests, TestCase{
		Name: "should resolve recursive file exclusions during scan preparation [E2E-CLI-137]",
		Args: args{
			Args: []cmdArgs{
				{"scan", "-p", root, "--exclude-paths", root + "/**/[" + "," + root + "/**/excluded.tf",
					"--include-queries", "568a4d22-3517-44a6-a7ad-6a7eed88722c", "--disable-secrets",
					"-o", "/path/e2e/output", "--output-name", reportName, "--report-formats", "json",
					"--log-path", "/path/e2e/output/" + logName},
			},
			ExpectedResult: []ResultsValidation{
				{ResultsFile: reportName, ResultsFormats: []string{"json"}},
			},
			ExpectedLog: LogValidation{
				LogFile: logName,
				ValidationFunc: func(logText string) bool {
					// The analyzer checks three candidates, and the file provider checks the pattern at startup.
					return strings.Count(logText, "failed to get exclude path ") == expectedMalformedGlobErrors
				},
			},
		},
		WantStatus: []int{40},
	})
}
