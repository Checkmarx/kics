package Cx

import data.generic.common as common_lib

CxPolicy[result] {
	doc := input.document[_]
	endswith(lower(doc.file), ".json")
	output := doc.outputs[name]
	result := output_result(doc.id, output, [], name)
}

CxPolicy[result] {
	entry := inline_deployments[_]
	scope := array.concat(entry.path, ["properties", "template"])
	output := entry.deployment.properties.template.outputs[name]
	result := output_result(entry.documentId, output, scope, name)
}

output_result(document_id, output, scope, name) = result {
	unprotected_type(output.type)
	contains_callback_url(output.value)

	path := array.concat(scope, ["outputs", name, "value"])
	result := {
		"documentId": document_id,
		"resourceType": "outputs",
		"resourceName": name,
		"searchKey": search_key(path),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "The callback URL output should use secureString or secureObject.",
		"keyActualValue": sprintf("The callback URL is exposed through an output of type %s.", [output.type]),
		"searchLine": common_lib.build_search_line(path, []),
	}
}

CxPolicy[result] {
	entry := inline_deployments[_]
	deployment := entry.deployment
	parameter := deployment.properties.parameters[name]
	type := deployment.properties.template.parameters[name].type
	unprotected_type(type)
	contains_callback_url(parameter.value)

	path := array.concat(entry.path, ["properties", "parameters", name, "value"])
	result := parameter_result(entry.documentId, deployment.type, deployment.name, path, type)
}

parameter_result(document_id, resource_type, resource_name, path, parameter_type) = result {
	result := {
		"documentId": document_id,
		"resourceType": resource_type,
		"resourceName": resource_name,
		"searchKey": search_key(path),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "The callback URL input should use a secureString or secureObject parameter.",
		"keyActualValue": sprintf("The callback URL is passed through a parameter of type %s.", [parameter_type]),
		"searchLine": common_lib.build_search_line(path, []),
	}
}

inline_deployments[entry] {
	doc := input.document[_]
	endswith(lower(doc.file), ".json")
	[path, deployment] := walk(doc.resources)
	is_deployment(deployment)
	is_object(deployment.properties.template)
	count(path) % 4 == 1
	not invalid_deployment_path(path)
	not has_non_deployment_ancestor(doc.resources, path)
	entry := {
		"documentId": doc.id,
		"path": array.concat(["resources"], path),
		"deployment": deployment,
	}
}

is_deployment(resource) {
	is_object(resource)
	lower(resource.type) == "microsoft.resources/deployments"
}

invalid_deployment_path(path) {
	component := path[index]
	expected := {1: "properties", 2: "template", 3: "resources"}[index % 4]
	component != expected
}

has_non_deployment_ancestor(resources, path) {
	index := numbers.range(0, count(path) - 1)[_]
	index % 4 == 0
	index < count(path) - 1
	ancestor_path := array.concat(["resources"], array.slice(path, 0, index + 1))
	ancestor := object.get({"resources": resources}, ancestor_path, {})
	not is_deployment(ancestor)
}

search_key(path) = key {
	remainder := [search_key_component(path[index]) | index := numbers.range(1, count(path) - 1)[_]]
	key := concat("", array.concat([path[0]], remainder))
}

search_key_component(component) = key {
	is_number(component)
	key := sprintf("[%d]", [component])
} else = key {
	key := sprintf(".%s", [component])
}

# Limit findings to ARM types with known protection semantics.
unprotected_type(type) {
	lower(type) == {"string", "object", "array", "int", "bool"}[_]
}

contains_callback_url(value) {
	[_, expression] := walk(value)
	is_string(expression)
	startswith(expression, "[")
	endswith(expression, "]")
	not startswith(expression, "[[")

	# Discard quoted literals before identifying calls. Normalize known safe
	# bracket property lookups so their names survive that step.
	fields := "method|basepath|relativepath|relativepathparameters"
	properties := sprintf("(?i)\\[\\s*'(%s)'\\s*\\]", [fields])
	code := regex.replace(expression, properties, ".$1")
	unquoted := regex.replace(code, "'(?:''|\\\\.|[^'\\\\])*'", "''")
	calls := regex.split("(?i)\\blistcallbackurl\\s*\\(", unquoted)
	count(calls) > 1
	index := numbers.range(1, count(calls) - 1)[_]
	arguments := concat("listcallbackurl(", array.slice(calls, index, count(calls)))
	suffix := suffix_after_call(arguments)
	not safe_field_access(calls[index - 1], suffix, fields)
}

safe_field_access(_, suffix, fields) {
	regex.match(sprintf("(?i)^\\s*\\.\\s*(%s)\\b", [fields]), suffix)
}

safe_field_access(prefix, suffix, fields) {
	# A grouping parenthesis can wrap the receiver, as in (call()).method.
	# Require an expression delimiter so a wrapper function is not treated as a group.
	group := regex.find_all_string_submatch_n("(?i)(?:^|[\\[(,:?=])\\s*((?:\\(\\s*)+)(?:[a-z_][a-z0-9_]*\\.)?$", prefix, 1)[0][1]
	depth := count(split(group, "(")) - 1
	pattern := sprintf("(?i)^(?:\\s*\\)){%d}\\s*\\.\\s*(%s)\\b", [depth, fields])
	regex.match(pattern, suffix)
}

# Locate the call's matching closing parenthesis, even when arguments
# contain other function calls. The quoted text has already been skipped.
suffix_after_call(arguments) = suffix {
	segments := split(arguments, ")")
	count(segments) > 1
	closings := {index |
		index := numbers.range(0, count(segments) - 2)[_]
		prefix := concat(")", array.slice(segments, 0, index + 1))
		count(split(prefix, "(")) - 1 == index
	}
	closing := min(closings)
	suffix := concat(")", array.slice(segments, closing + 1, count(segments)))
}
