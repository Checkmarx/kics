package testcases

// E2E-CLI-112 - KICS scan
// should report one result per instruction when instructions of a stage resolve to the same text, through ARG
// or ENV values or by being written the same way, each at its own line, and, with the new similarity ID, each
// with its own similarity ID
func init() { //nolint
	testSample := TestCase{
		Name: "should report every dockerfile instruction that resolves to the same text [E2E-CLI-112]",
		Args: args{
			Args: []cmdArgs{
				[]string{"scan", "-o", "/path/e2e/output",
					"--output-name", "E2E_CLI_112_RESULT",
					"-p", "/path/e2e/fixtures/samples/dockerfile-same-resolved-instructions.dockerfile",
					"--include-queries", "f4a6bcd3-e231-4acf-993c-aa027be50d2e",
				},
				[]string{"scan", "-o", "/path/e2e/output",
					"--output-name", "E2E_CLI_112_NEW_SIMID_RESULT",
					"-p", "/path/e2e/fixtures/samples/dockerfile-same-resolved-instructions.dockerfile",
					"--include-queries", "f4a6bcd3-e231-4acf-993c-aa027be50d2e",
					"--kics_compute_new_simid",
				},
			},
			ExpectedResult: []ResultsValidation{
				{
					ResultsFile:    "E2E_CLI_112_RESULT",
					ResultsFormats: []string{"json"},
				},
				{
					ResultsFile:    "E2E_CLI_112_NEW_SIMID_RESULT",
					ResultsFormats: []string{"json"},
				},
			},
		},
		WantStatus: []int{30, 30},
	}

	Tests = append(Tests, testSample)
}
