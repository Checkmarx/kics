package testcases

import "strings"

// E2E-CLI-119 verifies applied object defaults and known or unresolved caller values.
func init() { //nolint:gochecknoinits // Register the case in the shared CLI suite.
	Tests = append(Tests, TestCase{
		Name: "should resolve optional Terraform object attributes for known inputs [E2E-CLI-119]",
		Args: args{Args: []cmdArgs{{
			"scan", "--path", "/path/test/fixtures/terraform-optional-attributes",
			"--queries-path", "/path/assets/queries", "--libraries-path", "/path/assets/libraries",
			"--include-queries", "5400f379-a347-4bdd-a032-446465fdcc6f",
			"--no-color", "--no-progress", "--disable-secrets", "--ignore-on-exit", "results",
		}}},
		WantStatus: []int{0},
		Validation: func(output string) bool {
			return strings.Contains(output, "Trusted Microsoft Services Not Enabled, Severity: MEDIUM, Results: 2;") &&
				strings.Contains(output, "storage.tf:62;") && strings.Contains(output, "storage.tf:69;") &&
				!strings.Contains(output, "storage.tf:48;") && !strings.Contains(output, "storage.tf:55;")
		},
	})
}
