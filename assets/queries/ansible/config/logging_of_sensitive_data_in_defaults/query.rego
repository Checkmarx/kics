package Cx

import data.generic.common as common_lib

# Every .cfg, .conf and .ini file is scanned as a possible Ansible file, but
# only an Ansible configuration has a [defaults] section with Ansible keys
# (or another Ansible section). Other tools, such as libuser and e2fsprogs,
# also use a [defaults] section, and must not be reported.
ansibleDefaultsKeys := {
	"action_plugins", "action_warnings", "allow_unsafe_lookups",
	"ansible_managed", "ask_pass", "ask_vault_pass", "become",
	"become_ask_pass", "become_method", "become_plugins", "become_user",
	"cache_plugins", "callback_plugins", "cliconf_plugins",
	"collections_path", "collections_paths", "command_warnings",
	"connection_plugins", "cow_selection", "cowsay_enabled_stencils",
	"deprecation_warnings", "display_skipped_hosts", "fact_caching",
	"fact_caching_connection", "fact_caching_prefix", "fact_caching_timeout",
	"filter_plugins", "force_color", "forks", "gathering",
	"host_key_checking", "httpapi_plugins", "interpreter_python",
	"inventory", "inventory_plugins", "jinja2_extensions", "library",
	"local_tmp", "log_path", "lookup_plugins", "module_name",
	"module_utils", "netconf_plugins", "nocows", "no_log", "poll_interval",
	"private_key_file", "private_role_vars", "remote_tmp", "remote_user",
	"roles_path", "ssh_args", "strategy_plugins", "system_warnings",
	"terminal_plugins", "transport", "vault_identity",
	"vault_password_file",
}

ansibleSections := {
	"colors", "diff", "galaxy", "inventory", "jinja2",
	"paramiko_connection", "persistent_connection",
	"privilege_escalation", "selinux", "ssh_connection", "tags",
}

isAnsibleConfig(document) {
	common_lib.valid_key(document.groups.defaults, ansibleDefaultsKeys[_])
} else {
	common_lib.valid_key(document.groups, ansibleSections[_])
}

CxPolicy[result] {
	defaultsGroup := input.document[i].groups.defaults

	isAnsibleConfig(input.document[i])

    not common_lib.valid_key(defaultsGroup, "no_log")

	result := {
		"documentId": input.document[i].id,
		"searchKey": "defaults",
		"issueType": "IncorrectValue",
		"resourceType": "n/a",
		"resourceName": "n/a",
		"keyExpectedValue": "no_log should be defined and set to 'true'",
		"keyActualValue": "no_log is not defined",
	}
}

CxPolicy[result] {
	defaultsGroup := input.document[i].groups.defaults

    defaultsGroup.no_log == false

	result := {
		"documentId": input.document[i].id,
		"searchKey": "defaults.no_log",
		"issueType": "IncorrectValue",
		"resourceType": "n/a",
		"resourceName": "n/a",
		"keyExpectedValue": "no_log should be set to 'true'",
		"keyActualValue": "no_log is set to 'false'",
	}
}
