package Cx

import data.generic.common as common_lib
import data.generic.serverlessfw as sfw_lib

CxPolicy[result] {
	document := input.document[i]
	aws_provider(document.provider)
	functions := configuration_map(document.functions)
	function := functions[name]
	is_object(function)
	not has_unresolved_function_part(document.functions, name)
	not common_lib.valid_key(function, "capacityProvider")
	resources := object.get(document, "resources", {})
	value := reserved_concurrency(resources, function, name)
	missing_reservation(value)

	result := {
		"documentId": document.id,
		"resourceType": sfw_lib.resourceTypeMapping("function", "aws"),
		"resourceName": name,
		"searchKey": sprintf("functions.%s", [name]),
		"issueType": "MissingAttribute",
		"keyExpectedValue": "The function should have reserved concurrency configured",
		"keyActualValue": "The function has no reserved concurrency configured",
		"searchLine": common_lib.build_search_line(function_path(document.functions, name), []),
	}
}

aws_provider(provider) {
	provider == "aws"
}

aws_provider(provider) {
	provider.name == "aws"
}

# Serverless merges inline configuration blocks in array order.
configuration_map(value) = merged {
	is_array(value)
	not has_unresolved_entries(value)
	merged := object.union_n([entry | entry := value[_]; is_object(entry)])
} else = value {
	is_object(value)
} else = {} {
	is_null(value)
}

has_unresolved_entries(value) {
	entry := value[_]
	not is_object(entry)
	not is_null(entry)
}

has_unresolved_function_part(value, name) {
	is_array(value)
	part := value[_][name]
	not is_object(part)
	not is_null(part)
}

function_path(functions, name) = path {
	is_array(functions)
	indices := [i | entry := functions[i]; is_object(entry[name])]
	path := ["functions", min(indices), name]
} else = ["functions", name] {
	is_object(functions)
}

reserved_concurrency(source_resources, function, name) = value {
	resources := configuration_map(source_resources)
	configured := object.get(function, "reservedConcurrency", null)
	normalized := replace(replace(name, "-", "Dash"), "_", "Underscore")
	logical_id := concat("", [upper(substring(normalized, 0, 1)), substring(normalized, 1, -1), "LambdaFunction"])
	not has_unresolved_resource_part(source_resources, logical_id)
	merged := reservation_override(resources, "Resources", logical_id, configured)
	value := reservation_override(resources, "extensions", logical_id, merged)
}

has_unresolved_resource_part(value, logical_id) {
	is_array(value)
	part := value[_]
	is_object(part)
	section := ["Resources", "extensions"][_]
	not reservation_properties(part, section, logical_id)
}

reservation_override(resources, section, logical_id, inherited) = value {
	properties := reservation_properties(resources, section, logical_id)
	value := object.get(properties, "ReservedConcurrentExecutions", inherited)
}

# An unresolved import can supply a reservation at any of these levels.
reservation_properties(resources, section, logical_id) = properties {
	definitions := object.get(resources, section, {})
	is_object(definitions)
	definition := object.get(definitions, logical_id, {})
	is_object(definition)
	properties := object.get(definition, "Properties", {})
	is_object(properties)
}

missing_reservation(value) {
	no_reservation(value)
}

missing_reservation(value) {
	branches := value["Fn::If"]
	is_array(branches)
	count(branches) == 3
	no_reservation(branches[1])
	no_reservation(branches[2])
}

no_reservation(value) {
	is_null(value)
}

no_reservation(value) {
	value.Ref == "AWS::NoValue"
}

# The YAML parser retains the scalar from short-form !Ref.
no_reservation(value) {
	value == "AWS::NoValue"
}
