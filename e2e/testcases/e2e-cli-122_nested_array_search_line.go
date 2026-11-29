package testcases

import "strings"

// E2E-CLI-122 verifies an array item is reported on its own source line.
func init() { //nolint:gochecknoinits // Register the case with the CLI test harness.
	const sample = "/path/assets/queries/googleDeploymentManager/gcp/not_proper_email_account_in_use/test/positive1.yaml"
	const query = "/path/e2e/fixtures/samples/nested-array-search-line-query"

	scan := func(extra ...string) cmdArgs {
		return append(cmdArgs{
			"scan", "-p", sample, "-q", query, "-b", "/path/assets/libraries",
			"--disable-secrets", "--no-color", "--no-progress",
		}, extra...)
	}
	Tests = append(Tests, TestCase{
		Name:       "reports the indexed array member in both similarity ID modes [E2E-CLI-122]",
		Args:       args{Args: []cmdArgs{scan(), scan("--kics_compute_new_simid=true")}},
		WantStatus: []int{30, 30},
		Validation: func(output string) bool {
			return strings.Contains(output, "Not Proper Email Account In Use") &&
				strings.Contains(output, "positive1.yaml:10;") &&
				strings.Contains(output, "TOTAL: 1;")
		},
	})
}
