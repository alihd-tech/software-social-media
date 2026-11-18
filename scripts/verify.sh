#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
: "${TEST_DATABASE_URL:?Use a disposable PostgreSQL database; never production}"
(cd backend && go mod tidy && go vet ./... && go test -race ./... && go build ./cmd/...)
(cd frontend && npm install --no-audit --no-fund && npm run typecheck && npx expo export --platform web)
python3 - <<'PY'
import pathlib
try:
    import yaml
except ImportError:
    raise SystemExit("Install PyYAML in an isolated environment to validate OpenAPI.")
class UniqueLoader(yaml.SafeLoader): pass
def mapping(loader,node,deep=False):
    result={}
    for k,v in node.value:
        key=loader.construct_object(k,deep=deep)
        if key in result: raise ValueError("duplicate YAML key: "+str(key))
        result[key]=loader.construct_object(v,deep=deep)
    return result
UniqueLoader.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG,mapping)
p=pathlib.Path("packages/contracts/openapi.yaml")
spec=yaml.load(p.read_text(),Loader=UniqueLoader)
def walk(x):
    if isinstance(x,dict):
        if "$ref" in x and x["$ref"].startswith("#/"):
            target=spec
            for part in x["$ref"][2:].split("/"): target=target[part]
        for value in x.values(): walk(value)
    elif isinstance(x,list):
        for value in x: walk(value)
walk(spec)
print("OpenAPI YAML and local references valid")
PY
