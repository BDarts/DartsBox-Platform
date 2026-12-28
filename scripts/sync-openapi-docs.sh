#!/bin/sh
set -eu

platform_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
docs_dir=${DARTSBOX_DOCS_PATH:-"$platform_dir/../docs"}
mkdir -p "$docs_dir/public/openapi"
cp "$platform_dir/openapi/v1.yaml" "$docs_dir/public/openapi/v1.yaml"
printf 'Synced OpenAPI contract to %s/public/openapi/v1.yaml\n' "$docs_dir"
