package testcases

// E2E-CLI-119 verifies that the scan payload preserves YAML scalar types.
func init() { //nolint
	Tests = append(Tests, TestCase{
		Name: "should distinguish numeric and quoted YAML floats [E2E-CLI-119]",
		Args: args{
			Args: []cmdArgs{{
				"scan", "--path", "/path/e2e/fixtures/samples/cicd-yaml-scalar",
				"--type", "cicd", "--no-progress", "--disable-secrets", "--ignore-on-exit", "results",
				"--payload-path", "/path/e2e/output/E2E_CLI_119.json",
			}},
			ExpectedPayload: []string{"E2E_CLI_119.json"},
		},
		WantStatus: []int{0},
	})
}
