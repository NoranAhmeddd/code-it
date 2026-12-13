#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MANIFEST="${SCRIPT_DIR}/versions.json"
VERSION_OVERRIDE="${1:-}"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker CLI is required" >&2
  exit 1
fi

build_one() {
  local key="$1"
  local repo dockerfile version
  repo=$(python3 -c "import json; d=json.load(open('$MANIFEST')); print(d['images']['$key']['repository'])")
  dockerfile=$(python3 -c "import json; d=json.load(open('$MANIFEST')); print(d['images']['$key']['dockerfile'])")
  version=$(python3 -c "import json; d=json.load(open('$MANIFEST')); print(d['images']['$key']['version'])")
  if [[ -n "$VERSION_OVERRIDE" ]]; then
    version="$VERSION_OVERRIDE"
  fi
  echo "Building ${repo}:${version} from ${dockerfile}..."
  docker build \
    --build-arg "IMAGE_VERSION=${version}" \
    -t "${repo}:${version}" \
    -t "${repo}:latest" \
    -f "${SCRIPT_DIR}/${dockerfile}" \
    "${SCRIPT_DIR}"
}

for lang in cpp python java; do
  build_one "$lang"
done

echo "All judge images built successfully."
