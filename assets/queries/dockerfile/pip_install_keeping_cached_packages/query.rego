package Cx

import data.generic.common as common_lib
import data.generic.dockerfile as dockerLib

CxPolicy[result] {
	resource := input.document[i].command[name][cmd]
	resource.Cmd == "run"

	count(resource.Value) == 1
	values := resource.Value[0]

	hasCacheFlag(values)

	stage := input.document[i].command[name]
	from_command := dockerLib.get_original_from_command(stage)
	result := {
		"documentId": input.document[i].id,
		"searchKey": dockerLib.add_line_hint(sprintf("%s={{%s}}.{{%s}}", [from_command.Value, name, values]), from_command.LineHint),
		"searchValue": values,
		"issueType": "IncorrectValue",
		"keyExpectedValue": "The '--no-cache-dir' flag should be set when running 'pip/pip3 install'",
		"keyActualValue": "The '--no-cache-dir' flag isn't set when running 'pip/pip3 install'",
		"searchLine": common_lib.build_search_line(["command", name, cmd], []),
	}
}

CxPolicy[result] {
	resource := input.document[i].command[name][cmd]
	resource.Cmd == "run"

	count(resource.Value) > 1

	isPip(resource.Value)

	not hasCacheFlagInList(resource.Value)

	stage := input.document[i].command[name]
	from_command := dockerLib.get_original_from_command(stage)
	result := {
		"documentId": input.document[i].id,
		"searchKey": dockerLib.add_line_hint(sprintf("%s={{%s}}.{{%s}}", [from_command.Value, name, resource.Original]), from_command.LineHint),
		"searchValue": concat(" ", resource.Value),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "The '--no-cache-dir' flag should be set when running 'pip/pip3 install'",
		"keyActualValue": "The '--no-cache-dir' flag isn't set when running 'pip/pip3 install'",
		"searchLine": common_lib.build_search_line(["command", name, cmd], []),
	}
}

hasCacheFlag(values) {
	commands = dockerLib.getCommands(values)

	some i
	instruction := commands[i]
	regex.match("pip(3)? (-(-)?[a-zA-Z]+ *)*install", instruction) == true
	not hasNoCacheFlag(instruction)
}

isPip(commands) {
	pip := {"pip", "pip3"}
	commands[j] == pip[x]
}

hasCacheFlagInList(commands) {
	hasNoCacheFlag(commands[_])
}

hasNoCacheFlag(instruction) {
	regex.match(`(^|[\s"'(])--no-cache(-dir)?([\s;"')&|]|$)`, instruction)
}
