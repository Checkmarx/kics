package Cx

import data.generic.common as common_lib
import data.generic.azureresourcemanager as arm_lib

CxPolicy[result] {
	doc := input.document[i]

	[path, value] = walk(doc)

	value.type == "Microsoft.Compute/virtualMachines"
	not is_windows(doc, value)
	arm_lib.isDisabledOrUndefined(doc, value.properties, "osProfile.linuxConfiguration.disablePasswordAuthentication")	

	issue := prepare_issue(doc, value)


	result := {
		"documentId": input.document[i].id,
		"resourceType": value.type,
		"resourceName": value.name,
		"searchKey": sprintf("%s.name=%s%s", [common_lib.concat_path(path), value.name, issue.sk]),
		"issueType": issue.issueType,
		"keyExpectedValue": issue.keyExpectedValue,
		"keyActualValue": issue.keyActualValue,
		"searchLine": common_lib.build_search_line(path, issue.sl),
	}
}

is_linux(doc, resource) {
	resource.properties.osProfile.linuxConfiguration
} else {
	os_type(doc, resource) == "linux"
}

is_windows(doc, resource) {
	resource.properties.osProfile.windowsConfiguration
} else {
	os_type(doc, resource) == "windows"
} else {
	# the image is only a fallback hint, explicit Linux settings take precedence
	not is_linux(doc, resource)
	image_is_windows(doc, resource)
}

os_type(doc, resource) = lower(value) {
	[value, _] := arm_lib.getDefaultValueFromParametersIfPresent(doc, resource.properties.storageProfile.osDisk.osType)
	is_string(value)
}

# exact names and not a "microsoft" substring, since Microsoft also publishes Linux images
windows_only_publishers := {
	"microsoftwindowsserver",
	"microsoftwindowsdesktop",
	"microsoftvisualstudio",
	"microsoftwindowsserverhpcpack",
}

# matches offers like "WindowsServer", "cis-windows-server" and "sql2022-ws2022"
windows_offer_pattern := `windows|(^|[^a-z])ws20[0-9]{2}`

image_is_windows(doc, resource) {
	publisher := image_reference_field(doc, resource, "publisher")
	windows_only_publishers[publisher]
} else {
	offer := image_reference_field(doc, resource, "offer")
	regex.match(windows_offer_pattern, offer)
}

image_reference_field(doc, resource, field) = lower(value) {
	[value, _] := arm_lib.getDefaultValueFromParametersIfPresent(doc, resource.properties.storageProfile.imageReference[field])
	is_string(value)
}

prepare_issue(doc, resource) = issue {
	disablePasswordAuthentication:= resource.properties.osProfile.linuxConfiguration.disablePasswordAuthentication
	[dpa_value, dpa_type] := arm_lib.getDefaultValueFromParametersIfPresent(doc, disablePasswordAuthentication)
	dpa_value == false

	issue := {
		"resourceType": resource.type,
		"resourceName": resource.name,
		"issueType": "IncorrectValue",
		"keyExpectedValue": "'disablePasswordAuthentication' should be set to true",
		"keyActualValue": sprintf("'disablePasswordAuthentication' %s is set to false",[dpa_type]),
		"sk": ".properties.osProfile.linuxConfiguration.disablePasswordAuthentication",
		"sl": ["properties", "osProfile", "linuxConfiguration", "disablePasswordAuthentication"],
	}
} else = issue {
	not resource.properties.osProfile.linuxConfiguration.disablePasswordAuthentication
	is_linux(doc, resource)

	issue := {
		"resourceType": resource.type,
		"resourceName": resource.name,
		"issueType": "MissingAttribute",
		"keyExpectedValue": "'disablePasswordAuthentication' should be set to true",
		"keyActualValue": "'linuxConfiguration.disablePasswordAuthentication' is not defined",
		"sk": "",
		"sl": ["name"],
	}
} else = issue {
	not resource.properties.osProfile.linuxConfiguration.disablePasswordAuthentication

	issue := {
		"resourceType": resource.type,
		"resourceName": resource.name,
		"issueType": "MissingAttribute",
		"keyExpectedValue": "'osProfile' authentication should be defined ('linuxConfiguration.disablePasswordAuthentication' set to true if the OS is Linux)",
		"keyActualValue": "Authentication is undefined and the OS type could not be determined",
		"sk": "",
		"sl": ["name"],
	}
}
