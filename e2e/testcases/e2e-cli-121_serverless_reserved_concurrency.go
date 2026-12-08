package testcases

import "strings"

func init() { //nolint
	Tests = append(Tests, TestCase{
		Name: "should report AWS Serverless functions without reserved concurrency [E2E-CLI-121]",
		Args: args{Args: []cmdArgs{{
			"scan", "--path", "/path/assets/queries/serverlessFW/serverless_function_without_reserved_concurrency/test",
			"--queries-path", "/path/assets/queries", "--libraries-path", "/path/assets/libraries",
			"--include-queries", "407f63ef-0543-4f31-bb2a-2dfb5872e945", "--disable-secrets",
			"--no-color", "--no-progress", "--ignore-on-exit", "results",
		}}},
		WantStatus: []int{0},
		Validation: func(output string) bool {
			output = strings.ReplaceAll(output, "\\", "/")
			for _, expected := range []string{
				"Serverless Function Without Reserved Concurrency, Severity: MEDIUM, Results: 11",
				"positive1.yml:5", "positive1.yml:7", "positive1.yml:10", "positive1.yml:13",
				"positive1.yml:16", "positive1.yml:20", "positive2.yaml:4",
				"positive3.yml:4", "positive3.yml:6", "positive4.yml:5", "positive4.yml:7",
				"TOTAL: 11;",
			} {
				if !strings.Contains(output, expected) {
					return false
				}
			}
			return true
		},
	})
}
