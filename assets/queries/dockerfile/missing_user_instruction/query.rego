package Cx

import data.generic.dockerfile as dockerLib

CxPolicy[result] {
	resource := input.document[i].command[name]
	dockerLib.check_multi_stage(name, input.document[i].command)

	not name == "scratch"
	not dockerLib.get_effective_command(name, input.document[i].command, "user")

	from_command := dockerLib.get_original_from_command(resource)

	result := {
		"documentId": input.document[i].id,
		"searchKey": dockerLib.add_line_hint(sprintf("%s={{%s}}", [from_command.Value, name]), from_command.LineHint),
		"issueType": "MissingAttribute",
		"keyExpectedValue": "The 'Dockerfile' should contain the 'USER' instruction",
		"keyActualValue": "The 'Dockerfile' does not contain any 'USER' instruction"
	}
}
