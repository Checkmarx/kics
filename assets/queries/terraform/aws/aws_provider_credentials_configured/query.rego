package Cx

import data.generic.common as common_lib

CxPolicy[result] {
	document := input.document[_]
	configurations := provider_configurations(document.provider.aws)
	[path_suffix, configuration] := configurations[_]
	attribute := ["access_key", "secret_key"][_]

	value := configuration[attribute]
	is_string(value)
	trim_space(value) != ""

	provider_path := array.concat(["provider", "aws"], path_suffix)
	search_path := array.concat(provider_path, [attribute])
	alias := object.get(configuration, "alias", "default")

	result := {
		"documentId": document.id,
		"resourceType": "provider",
		"resourceName": sprintf("aws.%s", [alias]),
		"searchKey": provider_search_key(configuration, attribute),
		"searchLine": common_lib.build_search_line(search_path, []),
		"issueType": "IncorrectValue",
		"keyExpectedValue": sprintf("AWS provider should obtain credentials without setting '%s'", [attribute]),
		"keyActualValue": sprintf("AWS provider sets '%s'", [attribute]),
	}
}

provider_configurations(provider) = [[[], provider]] {
	is_object(provider)
}

provider_configurations(provider) = configurations {
	is_array(provider)
	configurations := [[[index], configuration] | configuration := provider[index]]
}

provider_search_key(configuration, attribute) = key {
	alias := configuration.alias
	key := sprintf("provider.aws[%s].%s", [alias, attribute])
} else = key {
	key := sprintf("provider.aws.%s", [attribute])
}
