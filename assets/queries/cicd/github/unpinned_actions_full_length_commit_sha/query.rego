package Cx

import data.generic.common as common_lib

CxPolicy[result] {
	doc := input.document[i]
	uses := doc.jobs[j].steps[k].uses
	not isAllowed(uses)
	not isPinned(uses)
	not isRelative(uses)
	not isLocked(doc, uses)

	result := {
		"documentId": doc.id,
		"searchKey": sprintf("uses={{%s}}", [uses]),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "Action pinned to a full length commit SHA.",
		"keyActualValue": "Action is not pinned to a full length commit SHA.",
		"searchLine": common_lib.build_search_line(["jobs", j, "steps", k, "uses"], []),
	}
}

CxPolicy[result] {
	doc := input.document[i]
	uses := doc.jobs[j].uses
	not isAllowed(uses)
	not isPinned(uses)
	not isRelative(uses)
	not isLocked(doc, uses)

	result := {
		"documentId": doc.id,
		"searchKey": sprintf("uses={{%s}}", [uses]),
		"issueType": "IncorrectValue",
		"keyExpectedValue": "Action pinned to a full length commit SHA.",
		"keyActualValue": "Action is not pinned to a full length commit SHA.",
		"searchLine": common_lib.build_search_line(["jobs", j, "uses"], []),
	}
}

isAllowed(use) {
	allowed := ["actions/"]
	startswith(use, allowed[i])
}

isPinned(use) {
	regex.match("@[a-f0-9]{40}$", use)
}

isRelative(use) {
	allowed := ["./"]
	startswith(use, allowed[i])
}

isLocked(doc, use) {
	lock_doc := input.document[l]
	is_object(lock_doc.workflows)
	is_object(lock_doc.dependencies)
	locked_actions := lock_doc.workflows[wf_key]
	wf_key != "_kics_lines"
	is_array(locked_actions)
	workflowPathMatches(doc.file, wf_key, lock_doc.file)
	locked_actions[_] == use
	dep := lock_doc.dependencies[use]
	is_object(dep)
	is_string(dep.commit)
	regex.match("^(sha1-[a-f0-9]{40}|sha256-[a-f0-9]{64}|[a-f0-9]{40})$", dep.commit)
}

normalizePath(p) = norm {
	slashed := replace(p, "\\", "/")
	norm := trim_prefix(slashed, "./")
}

workflowPathMatches(doc_file, wf_key, lock_file) {
	doc_norm := normalizePath(doc_file)
	wf_norm := normalizePath(wf_key)
	lock_norm := normalizePath(lock_file)
	lockScopeMatches(doc_norm, wf_norm, lock_norm)
}

lockScopeMatches(doc_norm, wf_norm, lock_norm) {
	endswith(lock_norm, "/.github/workflows/actions.lock")
	repo_prefix := trim_suffix(lock_norm, ".github/workflows/actions.lock")
	doc_norm == sprintf("%s%s", [repo_prefix, wf_norm])
}

lockScopeMatches(doc_norm, wf_norm, lock_norm) {
	lock_norm == ".github/workflows/actions.lock"
	doc_norm == wf_norm
}

lockScopeMatches(doc_norm, wf_norm, lock_norm) {
	not endswith(lock_norm, "/.github/workflows/actions.lock")
	lock_norm != ".github/workflows/actions.lock"
	pathSuffixMatches(doc_norm, wf_norm)
}

pathSuffixMatches(doc_norm, wf_norm) {
	doc_norm == wf_norm
}

pathSuffixMatches(doc_norm, wf_norm) {
	endswith(doc_norm, sprintf("/%s", [wf_norm]))
}
