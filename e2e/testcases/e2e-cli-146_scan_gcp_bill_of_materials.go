package testcases

// E2E-CLI-146 checks the JSON inventory for Terraform and Deployment Manager.
func init() { //nolint:gochecknoinits // Register the case in the shared CLI suite.
	const terraform = "/path/assets/queries/terraform/gcp_bom/fi/test/positive.tf"
	const deploymentManager = "/path/assets/queries/googleDeploymentManager/gcp_bom/pd/test/positive.yaml"

	testSample := TestCase{
		Name: "should include Google Cloud resources in the bill of materials [E2E-CLI-146]",
		Args: args{
			Args: []cmdArgs{
				{"scan", "-p", terraform, "--bom", "--report-formats", "json",
					"--include-queries", "c9d81239-c818-4869-9917-1570c62b81fd",
					"-o", "/path/e2e/output", "--output-name", "gcp-terraform-bom"},
				{"scan", "-p", deploymentManager, "--bom", "--report-formats", "json",
					"--include-queries", "268c65a8-58ad-43e4-9019-1a9bbc56749f",
					"-o", "/path/e2e/output", "--output-name", "gcp-deployment-manager-bom"},
			},
			ExpectedResult: []ResultsValidation{
				{ResultsFile: "gcp-terraform-bom", ResultsFormats: []string{"json-bom"}},
				{ResultsFile: "gcp-deployment-manager-bom", ResultsFormats: []string{"json-bom"}},
			},
		},
		WantStatus: []int{0, 0},
	}

	Tests = append(Tests, testSample)
}
