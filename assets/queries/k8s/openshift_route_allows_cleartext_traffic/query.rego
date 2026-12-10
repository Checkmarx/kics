package Cx

import data.generic.common as common_lib

CxPolicy[result] {
	route := input.document[_]
	route.apiVersion == "route.openshift.io/v1"
	route.kind == "Route"
	is_object(route.spec)
	finding := cleartext_finding(route.spec)

	result := {
		"documentId": route.id,
		"resourceType": route.kind,
		"resourceName": route.metadata.name,
		"searchKey": sprintf("metadata.name={{%s}}.%s", [route.metadata.name, finding.key]),
		"issueType": finding.issueType,
		"keyExpectedValue": finding.expected,
		"keyActualValue": finding.actual,
		"searchLine": common_lib.build_search_line(finding.path, []),
	}
}

cleartext_finding(spec) = finding {
	object.get(spec, "tls", null) == null
	finding := {
		"key": "spec",
		"path": ["spec"],
		"issueType": "MissingAttribute",
		"expected": "spec.tls should configure TLS termination",
		"actual": "spec.tls is undefined",
	}
} else = finding {
	spec.tls.insecureEdgeTerminationPolicy == "Allow"
	termination := object.get(spec.tls, "termination", "edge")
	termination == {"edge", "reencrypt"}[_]
	finding := {
		"key": "spec.tls.insecureEdgeTerminationPolicy",
		"path": ["spec", "tls", "insecureEdgeTerminationPolicy"],
		"issueType": "IncorrectValue",
		"expected": "spec.tls.insecureEdgeTerminationPolicy should be None or Redirect",
		"actual": "spec.tls.insecureEdgeTerminationPolicy is Allow",
	}
}
