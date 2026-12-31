package generic.dockerfile

getPackages(commands, command) = output {
	index := indexof(commands, command[0])
	len := count(command[0])

	commandWithAll := substring(commands, len + index, count(commands))

	contains(commandWithAll, ";")
	commandWithAllNoTabs:= replace(commandWithAll, "\t", "")
	commandWithAllSplit := split(commandWithAllNoTabs, ";")

	packages := split(trim_space(commandWithAllSplit[0]), " ")

	output = packages
}else = output {
	index := indexof(commands, command[0])
	len := count(command[0])

	commandWithAll := substring(commands, len + index, count(commands))

	contains(commandWithAll, "&&")
	commandWithAllSplit := split(commandWithAll, "&&")

	packages := split(commandWithAllSplit[0], " ")

	output = packages
}else = output {
	index := indexof(commands, command[0])
	len := count(command[0])

	commandWithAll := substring(commands, len + index, count(commands))

	not contains(commandWithAll, ";")
    not contains(commandWithAll, "&&")

	packages := split(commandWithAll, " ")

	output = packages
}

getCommands(commands) = output{
	output := split(commands, "&&")
} else = output{
	output := split(commands, "; ")
}

withVersion(pack) {
	regex.match("[A-Za-z0-9_\\+-]+[-:][$](.+)", pack)
}

withVersion(pack) {
	regex.match("[A-Za-z0-9_\\+-]+[:-]([0-9]+.)+[0-9]+", pack)
}

withVersion(pack) {
	regex.match("[A-Za-z0-9_\\+-]+~?=(.+)", pack)
}

arrayContains(array, list) {
	contains(array[_], list[_])
}

check_multi_stage(imageName, images) {
    unsortedIndex := {x |
        images[name][i].Cmd == "from"
        x := {"Name": name, "Line": images[name][i].EndLine}
    }

    sortedIndex := sort(unsortedIndex)
    imageName == sortedIndex[minus(count(sortedIndex), 1)].Name
}

get_original_from_command(commands) = from_command {
	commands[i].Cmd == "from"
	from_command :=  {
		"Value": substring(commands[i].Original, 0, 4),
		"LineHint" : commands[i]._kics_line - 1
	}
}

add_line_hint(raw_search_key, lineHint) = searchKey {
	searchKey := sprintf("%s^%d", [raw_search_key, lineHint])
}

# last "cmd" instruction of a stage, including the ones inherited through FROM <alias>
get_effective_command(name, stages, cmd) = effective {
	lineage := graph.reachable({stage: parents | stages[stage]; parents := get_parent_stage(stage, stages)}, {name})

	last_line := max({command._kics_line | command := stages[lineage[_]][_]; command.Cmd == cmd})

	some stage, i
	lineage[stage]
	stages[stage][i].Cmd == cmd
	stages[stage][i]._kics_line == last_line
	effective := {"Stage": stage, "Command": stages[stage][i]}
}

# set with the latest earlier stage whose alias is used in FROM, empty for external images
get_parent_stage(name, stages) = parent {
	stages[name][i].Cmd == "from"
	from_command := stages[name][i]

	candidates := {{"Line": command._kics_line, "Name": stage} |
		command := stages[stage][_]
		command.Cmd == "from"
		command._kics_line < from_command._kics_line
		lower(command.Value[1]) == "as"
		lower(command.Value[2]) == lower(from_command.Value[0])
	}

	parent := {candidate.Name | candidate := candidates[_]; candidate.Line == max({c.Line | c := candidates[_]})}
}
