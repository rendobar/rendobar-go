"""Print the operations (METHOD /path) that the second OpenAPI document adds to the first."""
import json
import sys

METHODS = {"get", "put", "post", "delete", "patch", "head", "options"}


def operations(path):
    with open(path) as f:
        spec = json.load(f)
    return {f"{m.upper()} {p}" for p, item in spec.get("paths", {}).items() for m in item if m in METHODS}


if __name__ == "__main__":
    for op in sorted(operations(sys.argv[2]) - operations(sys.argv[1])):
        print(op)
