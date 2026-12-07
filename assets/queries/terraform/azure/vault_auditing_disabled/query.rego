package Cx

import data.generic.common as common_lib
import data.generic.terraform as tf_lib

CxPolicy[result] {
	resource := input.document[i].resource.azurerm_key_vault[name]

	count({x |
		diagnosticResource := input.document[x].resource.azurerm_monitor_diagnostic_setting[_]
		references_key_vault(diagnosticResource, name)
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
references_key_vault(diagnostic, name) {
	pattern := sprintf(`(^|[^.\w])azurerm_key_vault\.%s(\[([^\[\]]|\[[^\]]*\])*\]|\.\*)?\.id\b`, [name])
	regex.match(pattern, diagnostic.target_resource_id)
}

# matches each.value.id when for_each iterates over azurerm_key_vault.<name>
references_key_vault(diagnostic, name) {
	is_string(diagnostic.for_each)
	regex.match(sprintf(`(^|[^.\w])azurerm_key_vault\.%s([^\w-]|$)`, [name]), diagnostic.for_each)
	regex.match(`(^|[^.\w])each\.value\.id\b`, diagnostic.target_resource_id)
}
