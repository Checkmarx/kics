## Integrate KICS with Terraform Cloud

Configure the KICS run task in HCP Terraform (Terraform Cloud) to scan a completed plan during **Pre-apply**.

**Pre-plan** runs before Terraform creates the plan. Its run task payload omits the `plan_json_api_url` field that a plan scan needs. [HCP Terraform run task payload](https://developer.hashicorp.com/terraform/cloud-docs/api-docs/tasks/run-tasks-integration#post-plan-pre-apply-and-post-apply-properties)

### Configuring KICS as a Task Event Hook

In your organization's **Settings**, open **Run Tasks** and select **Create run task**. Give the task a name and use the following **Endpoint URL**.

```
https://kics.io/tfc/event?failOn=low
```

Select **Create** to save the run task.

Set `failOn` in the endpoint URL to the minimum severity that should fail the task.

The task accepts these severity values.

- `critical`
- `high`
- `medium`
- `low`
- `info`

The `failOn` query parameter requires a value.

### Adding KICS Event Hook to Workspace

1. In the workspace's **Settings**, open **Run Tasks**.
2. Next to **Pre-apply**, select **Add run task** and choose the KICS task.
3. Choose the enforcement level and select **Save**.

If the KICS task is already attached at **Pre-plan**, replace that assignment with **Pre-apply** and keep the intended enforcement level. [HCP Terraform workspace run tasks](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/settings/run-tasks#associate-run-tasks-with-a-workspace)

Only confirmed runs reach **Pre-apply**. A plan-only run finishes without triggering this task. [HCP Terraform run stages](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/states#the-pre-apply-stage)

If you already have a plan JSON file, you can scan it locally. This command writes the JSON report to `results/results.json`.

```sh
kics scan -p plan.json --report-formats json -o results
```

KICS writes the report even when findings cause a nonzero exit status.

### Example Results

Task Failed
<img src="https://raw.githubusercontent.com/Checkmarx/kics/master/docs/img/task_failed_tfcloud.png" width="850">

To see KICS Scan report press `Details` to download the html report and see all vulnerabilities found by KICS

Please keep in mind the report link is only active for 15 minutes

Task Passed
<img src="https://raw.githubusercontent.com/Checkmarx/kics/master/docs/img/task_success_tfcloud.png" width="850">
