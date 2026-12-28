# gets all types from a title types file (e.g. pr-title-types.yaml) and inserts them into the regex
#
# The types file is a flat YAML list ("- fix", "- feat", ...). It is parsed with the standard library
# so this script runs without installing PyYAML: validate-prs runs on the pull_request event, where
# fork PRs get no secrets, so the private package index cannot be used there.

import os


def load_types(yaml_file: str) -> list[str]:
    types = []
    with open(yaml_file, encoding="utf-8") as f:
        for raw_line in f:
            line = raw_line.split("#", 1)[0].strip()
            if not line:
                continue
            if not line.startswith("- "):
                raise ValueError(f"{yaml_file}: expected a flat list item ('- <type>'), got: {raw_line.rstrip()}")
            types.append(line[2:].strip().strip("'\""))
    if not types:
        raise ValueError(f"{yaml_file}: no title types found")
    return types


def yaml_to_regex(yaml_file: str) -> None:
    regex = "|".join(load_types(yaml_file))
    print(rf"^({regex})\(\w+\): \w")


if __name__ == "__main__":
    file_path = os.environ["FILE_PATH"]
    yaml_to_regex(file_path)
