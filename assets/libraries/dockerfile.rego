package generic.dockerfile

# shellSeparators end an install invocation. Later tokens are the next shell command, not packages.
shellSeparators = ["&&", "||", ";", "|"]

# earliestSeparatorIndex is the index of the first shell separator, or -1 when the command has none.
earliestSeparatorIndex(command) = idx {
	indexes := [i |
		shellSeparators[j]
		i := indexof(command, shellSeparators[j])
		i >= 0
	]

	count(indexes) > 0
	idx := min(indexes)
} else = idx {
	idx := -1
}

# commandBeforeSeparator keeps only the text before the first &&, ||, ;, or |.
commandBeforeSeparator(command) = trimmed {
	idx := earliestSeparatorIndex(command)
	idx >= 0
	trimmed := substring(command, 0, idx)
} else = unchanged {
	unchanged := command
}

getPackages(commands, command) = output {
	index := indexof(commands, command[0])
	len := count(command[0])

	commandWithAll := substring(commands, len + index, count(commands))
	commandBeforeSep := commandBeforeSeparator(commandWithAll)
	commandWithAllNoTabs := replace(commandBeforeSep, "\t", "")

	packages := split(trim_space(commandWithAllNoTabs), " ")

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