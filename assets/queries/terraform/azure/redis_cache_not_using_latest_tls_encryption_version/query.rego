package Cx

import data.generic.common as common_lib
import data.generic.terraform as tf_lib

CxPolicy[result] {
    resource := input.document[i].resource.azurerm_redis_cache[name]

    common_lib.valid_key(resource, "minimum_tls_version")
    resource.minimum_tls_version != "1.2"
    tls_version_val := resource.minimum_tls_version

	result := {
		"documentId": input.document[i].id,
		"resourceType": "azurerm_redis_cache",
		"resourceName": tf_lib.get_resource_name(resource, name),
		"searchKey": sprintf("azurerm_redis_cache[%s].minimum_tls_version", [name]),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "'minimum_tls_version' should be defined and set to '1.2'",
		"keyActualValue": sprintf("'minimum_tls_version' is defined to '%s'", [tls_version_val]),
		"searchLine": common_lib.build_search_line(["resource", "azurerm_redis_cache", name, "minimum_tls_version"], []),
		"remediation": json.marshal({
			"before": tls_version_val,
			"after": "1.2",
		}),
		"remediationType": "replacement",
	}
}

CxPolicy[result] {
    resource := input.document[i].resource.azurerm_redis_cache[name]

    not common_lib.valid_key(resource, "minimum_tls_version")
    not provider_tls_default_is_secure(input.document[i], resource)

	result := {
		"documentId": input.document[i].id,
		"resourceType": "azurerm_redis_cache",
		"resourceName": tf_lib.get_resource_name(resource, name),
		"searchKey": sprintf("azurerm_redis_cache[%s]", [name]),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "'minimum_tls_version' should be defined and set to '1.2'",
		"keyActualValue": "'minimum_tls_version' is not defined",
		"searchLine": common_lib.build_search_line(["resource", "azurerm_redis_cache", name], []),
		"remediation": "minimum_tls_version = \"1.2\"",
		"remediationType": "addition",
	}
}

# AzureRM 3.0 changed this default to TLS 1.2. Only use a provider
# requirement from the same Terraform module.
provider_tls_default_is_secure(doc, resource) {
	reference := object.get(resource, "provider", "azurerm")
	provider_name := split(trim_suffix(trim_prefix(reference, "${"), "}"), ".")[0]
	provider_name == "azurerm"
	module_dir := tf_lib.source_module_directory(doc.file)
	config := input.document[_]
	tf_lib.source_module_directory(config.file) == module_dir
	constraint := azurerm_constraint(config)
	bound := trim_space(split(constraint, ",")[_])
	groups := regex.find_all_string_submatch_n(`^(?:~>|>=|>|=)?\s*([0-9]+)(?:\.[0-9]+){0,2}$`, bound, 1)
	to_number(groups[0][1]) >= 3
}

azurerm_constraint(config) = constraint {
	provider := config.terraform.required_providers.azurerm
	is_string(provider)
	constraint := provider
} else = constraint {
	provider := config.terraform.required_providers.azurerm
	source := object.get(provider, "source", "hashicorp/azurerm")
	source == {"hashicorp/azurerm", "registry.terraform.io/hashicorp/azurerm"}[_]
	constraint := provider.version
	is_string(constraint)
}
