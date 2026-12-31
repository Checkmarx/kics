package Cx

import data.generic.common as common_lib
import data.generic.dockerfile as dockerLib

CxPolicy[result] {
	runCmd := input.document[i].command[name][cmd]
	is_run_cmd(runCmd)

	fullCmd := concat(" ", runCmd.Value)

	splittedCmd := regex.split(`(\&\& | \|\| | \| | \& | \;)`, fullCmd)

	currentCmd := splittedCmd[_]
	re_match(npm_install, currentCmd)

	# only what comes after the install command can be a package
	tokens := split(regex.split(npm_install, currentCmd)[1], " ")
	refactor_tokens := [x | x := tokens[_]; x != ""]

	token := refactor_tokens[_]

	not valid_match(token)

	stage := input.document[i].command[name]
	from_command := dockerLib.get_original_from_command(stage)
	result := {
		"documentId": input.document[i].id,
		"searchKey": dockerLib.add_line_hint(sprintf("%s={{%s}}.{{%s}}", [from_command.Value, name, runCmd.Original]), from_command.LineHint),
		"issueType": "IncorrectValue",
		"keyExpectedValue": sprintf("'%s' uses npm install with a pinned version", [runCmd.Original]),
		"keyActualValue": sprintf("'%s' does not uses npm install with a pinned version", [runCmd.Original]),
		"searchLine": common_lib.build_search_line(["command", name, cmd], []),
	}
}

# "npm" must be the whole command name, so "pnpm" is not matched
npm_install := `(^|[^\w-])npm (install|i|add) `

is_run_cmd(com) {
	com.Cmd == "run"
}

valid_match(token) {
	startswith(token, "git") # npm install from git repository
} else {
	startswith(token, "-")
} else {
	hasScope := re_match("@.+/.*", token)
	hasScope

	scopeEnd := indexof(token, "/")
	packageID := substring(token, scopeEnd + 1, count(token) - scopeEnd)
	atIndex := indexof(packageID, "@")
	atIndex != -1 #package must refer the version or tag
} else {
	hasScope := re_match("@.+/.*", token)
	not hasScope
	atIndex := indexof(token, "@")
	atIndex != -1 #package must refer the version or tag
}
