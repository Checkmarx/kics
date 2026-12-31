package testcases

// E2E-CLI-111 - KICS scan
// should report the line of the flagged instruction when its search key holds ARG and ENV values
// resolved by the parser, which do not appear verbatim in the file, instead of falling back to the FROM line
func init() { //nolint
	testSample := TestCase{
		Name: "should detect the line of dockerfile instructions with resolved ARG and ENV variables [E2E-CLI-111]",
		Args: args{
			Args: []cmdArgs{
				[]string{"scan", "-o", "/path/e2e/output",
					"--output-name", "E2E_CLI_111_RESULT",
					"-p", "/path/e2e/fixtures/samples/dockerfile-variable-line-detection.dockerfile",
					"--include-queries", "f4a6bcd3-e231-4acf-993c-aa027be50d2e",
				},
			},
			ExpectedResult: []ResultsValidation{
				{
					ResultsFile:    "E2E_CLI_111_RESULT",
					ResultsFormats: []string{"json"},
				},
			},
		},
		WantStatus: []int{30},
	}

	Tests = append(Tests, testSample)
}
