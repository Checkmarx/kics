package testcases

import "strings"

// E2E-CLI-110 verifies the Kubernetes scan path for OpenShift workloads and routes.
func init() { //nolint:gochecknoinits // Register these cases with the CLI test suite.
	const catalog = "/path/assets/queries/k8s/"
	for _, tc := range []struct {
		name     string
		query    string
		fixture  string
		output   string
		expected []string
	}{
		{name: "service matches an OpenShift pod template", query: "service_does_not_target_pod",
			fixture: "negative7.yaml", output: "E2E_CLI_110_SERVICE_MATCH", expected: []string{"TOTAL: 0;"}},
		{name: "service ignores foreign and unrelated templates", query: "service_does_not_target_pod",
			fixture: "positive3.yaml", output: "E2E_CLI_110_SERVICE_NAMESPACE",
			expected: []string{"Service Does Not Target Pod", "positive3.yaml:7;", "TOTAL: 1;"}},
		{name: "reports an OpenShift workload with token automount", query: "service_account_token_automount_not_disabled",
			fixture: "positive3.yaml", output: "E2E_CLI_110_TOKEN",
			expected: []string{"Service Account Token Automount Not Disabled", "positive3.yaml:8;", "TOTAL: 1;"}},
		{name: "reports cleartext OpenShift routes", query: "openshift_route_allows_cleartext_traffic",
			fixture: "positive1.yaml", output: "E2E_CLI_110_ROUTE",
			expected: []string{"OpenShift Route Allows Cleartext Traffic", "positive1.yaml:5;",
				"positive1.yaml:20;", "positive1.yaml:32;", "TOTAL: 3;"}},
	} {
		queryPath := catalog + tc.query
		command := cmdArgs{
			"scan", "-p", queryPath + "/test/" + tc.fixture, "-q", queryPath, "--type", "Kubernetes",
			"--disable-secrets", "--no-color", "--no-progress", "--verbose", "--ignore-on-exit", "results",
			"--output-path", "/path/e2e/output", "--output-name", tc.output, "--report-formats", "json,sarif",
		}
		Tests = append(Tests, TestCase{
			Name: tc.name + " [E2E-CLI-110]",
			Args: args{
				Args: []cmdArgs{command},
				ExpectedResult: []ResultsValidation{{
					ResultsFile:    tc.output,
					ResultsFormats: []string{"json", "sarif"},
				}},
			},
			WantStatus: []int{0},
			Validation: func(output string) bool {
				if !strings.Contains(output, "Queries failed to execute: 0") {
					return false
				}
				for _, expected := range tc.expected {
					if !strings.Contains(output, expected) {
						return false
					}
				}
				return true
			},
		})
	}
}
