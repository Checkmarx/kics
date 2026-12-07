package Cx

import data.generic.common as common_lib
import data.generic.terraform as tf_lib

CxPolicy[result] {
	resource := input.document[i].resource.azurerm_key_vault[name]

	count({x |
		diagnosticResource := input.document[x].resource.azurerm_monitor_diagnostic_setting[_]
		references_key_vault(diagnosticResource.target_resource_id, name)
	}) == 0

	result := {
		"documentId": input.document[i].id,
		"resourceType": "azurerm_key_vault",
		"resourceName": tf_lib.get_resource_name(resource, name),
		"searchKey": sprintf("azurerm_key_vault[%s]", [name]),
		"issueType": "MissingAttribute",
		"keyExpectedValue": "'azurerm_key_vault' should be associated with 'azurerm_monitor_diagnostic_setting'",
		"keyActualValue": "'azurerm_key_vault' is not associated with 'azurerm_monitor_diagnostic_setting'",
		"searchLine": common_lib.build_search_line(["resource", "azurerm_key_vault", name], []),
	}
}

# matches azurerm_key_vault.<name>.id, with optional index or splat (e.g. [each.key], [*], .*)
references_key_vault(target_resource_id, name) {
	pattern := sprintf(`(^|[^.\w])azurerm_key_vault\.%s(\[([^\[\]]|\[[^\]]*\])*\]|\.\*)?\.id\b`, [name])
	regex.match(pattern, target_resource_id)
}
