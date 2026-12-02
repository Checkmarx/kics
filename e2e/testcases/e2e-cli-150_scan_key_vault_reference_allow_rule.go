package testcases

import (
	"fmt"
	"strings"
)

// E2E-CLI-150 checks custom Key Vault exceptions and built-in secret detection.
func init() { //nolint:gochecknoinits // Registers the cases with the CLI test runner.
	const path = "/path/e2e/fixtures/samples/secrets/"
	const genericFinding = "Passwords And Secrets - Generic Password, Severity: HIGH, Results:"
	for _, tc := range []struct {
		name       string
		suffix     string
		addAllow   bool
		addSecrets bool
		findings   int
		references bool
	}{
		{name: "find all matching settings with default rules", suffix: "STOCK", addSecrets: true, findings: 5, references: true},
		{name: "use only custom rules when requested", suffix: "CUSTOM", addAllow: true},
		{name: "allow named references and keep other secret detections", suffix: "MERGED", addAllow: true, addSecrets: true, findings: 3},
	} {
		outputName := "E2E_CLI_150_" + tc.suffix
		scan := cmdArgs{
			"scan", "--no-color", "--no-progress", "--preview-lines", "1",
			"--path", path + "key_vault_reference.tf",
			"--queries-path", "/path/assets/queries", "--libraries-path", "/path/assets/libraries",
			"--output-path", "/path/e2e/output", "--output-name", outputName,
			"--report-formats", "json", "--ignore-on-exit", "results",
		}
		if tc.addAllow {
			scan = append(scan, "--secrets-regexes-path", path+"key_vault_reference_allow_rule.json")
		}
		if tc.addSecrets {
			scan = append(scan, "--include-queries", "a88baa34-e2ad-44ea-ad6f-8cac87bc7c71")
		}
		Tests = append(Tests, TestCase{
			Name: "should " + tc.name + " [E2E-CLI-150]",
			Args: args{
				Args:           []cmdArgs{scan},
				ExpectedResult: []ResultsValidation{{ResultsFile: outputName, ResultsFormats: []string{"json"}}},
			},
			WantStatus: []int{0},
			Validation: func(output string) bool {
				if tc.findings == 0 {
					return !strings.Contains(output, genericFinding)
				}
				return strings.Contains(output, fmt.Sprintf("%s %d;", genericFinding, tc.findings)) &&
					strings.Count(output, "BACKUP_PASSWORD\" = <SECRET-MASKED-ON-PURPOSE>") == 2 &&
					strings.Contains(output, "UNRECOGNIZED_PASSWORD\" = <SECRET-MASKED-ON-PURPOSE>") &&
					strings.Contains(output, "PRIMARY_PASSWORD") == tc.references &&
					!strings.Contains(output, "unit-test-fixture-only") &&
					!strings.Contains(output, "not-a-reference")
			},
		})
	}
}
