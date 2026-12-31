package Cx

import data.generic.common as common_lib
import data.generic.terraform as tf_lib

CxPolicy[result] {
	resource := input.document[i].resource.aws_iam_access_key[name]
	is_active(resource)

	user := get_user(resource)

	# only keys declared in the same file are compared
	sum([keys |
		access_key := input.document[i].resource.aws_iam_access_key[_]
		is_active(access_key)
		get_user(access_key) == user
		keys := number_of_keys(access_key)
	]) > 1

	result := {
		"documentId": input.document[i].id,
		"resourceType": "aws_iam_access_key",
		"resourceName": tf_lib.get_resource_name(resource, name),
		"searchKey": sprintf("aws_iam_access_key[%s].user", [name]),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "One Access Key associated with the same IAM User",
		"keyActualValue": "More than one Access Key associated with the same IAM User",
		"searchLine": common_lib.build_search_line(["resource", "aws_iam_access_key", name], ["user"]),
	}
}

is_active(access_key) {
	not access_key.status == "Inactive"
	not access_key.count == 0
}

get_user(access_key) = user {
	regex.match(`\beach\.`, access_key.user)
	user := {"name": split(access_key.user, ".")[1], "for_each": access_key.for_each}
} else = user {
	user := {"name": split(access_key.user, ".")[1]}
}

number_of_keys(access_key) = keys {
	is_number(access_key.count)
	not contains(access_key.user, "count.index")
	keys := access_key.count
} else = 1
