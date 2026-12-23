package Cx

import data.generic.k8s as k8sLib
import data.generic.common as common_lib

CxPolicy[result] {
	document := input.document
	metadata := document[i].metadata

	specInfo := k8sLib.getSpecInfo(document[i])

	types := {"initContainers", "containers"}
	containers := specInfo.spec[types[x]]
	check_image_content(containers[j])

	result := {
		"documentId": input.document[i].id,
		"resourceType": document[i].kind,
		"resourceName": metadata.name,
		"searchKey": sprintf("metadata.name={{%s}}.%s.%s.name={{%s}}.image", [metadata.name, specInfo.path, types[x], containers[j].name]),
		"issueType": "IncorrectValue",
		"keyExpectedValue": sprintf("metadata.name={{%s}}.%s.%s.name={{%s}}.image has not kubernetes-dashboard deployed", [metadata.name, specInfo.path, types[x], containers[j].name]),
		"keyActualValue": sprintf("metadata.name={{%s}}.%s.%s.name={{%s}}.image has kubernetes-dashboard deployed", [metadata.name, specInfo.path, types[x], containers[j].name]),
		"searchLine": common_lib.build_search_line(split(specInfo.path, "."), [types[x], j, "image"]),
	}
}

check_image_content(containers) {
	contains(containers.image, "kubernetes-dashboard")
}

check_image_content(containers) {
	contains(containers.image, "kubernetesui")
}
