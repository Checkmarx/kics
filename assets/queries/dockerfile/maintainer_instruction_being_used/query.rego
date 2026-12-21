package Cx

import data.generic.common as common_lib
import data.generic.dockerfile as dockerLib

CxPolicy[result] {
	resource := input.document[i].command[name][cmd]
	resource.Cmd == "maintainer"

	stage := input.document[i].command[name]
	from_command := dockerLib.get_original_from_command(stage)
	maintainer_command := substring(resource.Original, 0, 10)
	result := {
		"documentId": input.document[i].id,
		"searchKey": dockerLib.add_line_hint(sprintf("%s={{%s}}.%s={{%s}}", [from_command.Value, name, maintainer_command, resource.Value[0]]), from_command.LineHint),
		"searchValue": resource.Value[0],
		"issueType": "IncorrectValue",
		"keyExpectedValue": sprintf("Maintainer instruction being used in Label 'LABEL maintainer=%s'", [resource.Value[0]]),
		"keyActualValue": sprintf("Maintainer instruction not being used in Label 'MAINTAINER %s'", [resource.Value[0]]),
		"searchLine": common_lib.build_search_line(["command", name, cmd], []),
	}
}
