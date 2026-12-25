#!/bin/sh
# Test the distribution, not a second build. No microCMS credentials required.
set -eu
cd "$(dirname "$0")/.."
unset MICROCMS_SERVICE_ID MICROCMS_API_KEY
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
python3 - "$tmp" "$(go env GOOS)" "$(go env GOARCH)" <<'PY'
import hashlib
import itertools
import sys
import zipfile
from pathlib import Path

tmp, host, arch = sys.argv[1:]
dist = Path("dist")
project = "terraform-provider-microcms"
checksums, = dist.glob(f"{project}_*_SHA256SUMS")
version = checksums.name[len(project)+1:-len("_SHA256SUMS")]
# Terraform only resolves prerelease versions with an exact constraint.
import json
provider = {"source": "wato787/microcms", "version": "= " + version}
override = {"terraform": {"required_providers": {"microcms": provider}}}
Path(tmp, "override.tf.json").write_text(json.dumps(override))
expected = {}
for line in checksums.read_text().splitlines():
    digest, name = line.split()
    if name in expected:
        sys.exit(f"Duplicate checksum for {name}")
    expected[name] = digest

targets = set(itertools.product(("linux", "darwin", "windows"), ("amd64", "arm64")))
if (host, arch) not in targets:
    sys.exit(f"No native package for {host}/{arch}")
for os, cpu in sorted(targets):
    name = f"{project}_{version}_{os}_{cpu}.zip"
    archive = dist / name
    if hashlib.sha256(archive.read_bytes()).hexdigest() != expected.pop(name, None):
        sys.exit(f"Invalid checksum for {name}")
    binary = f"{project}_v{version}" + (".exe" if os == "windows" else "")
    with zipfile.ZipFile(archive) as z:
        if sorted(z.namelist()) != sorted([binary, "LICENSE", "README.md"]) or z.testzip():
            sys.exit(f"Unexpected or corrupt archive: {name}")
        if (os, cpu) == (host, arch):
            dest = Path(tmp, "mirror/registry.terraform.io/wato787/microcms", version, f"{os}_{cpu}")
            dest.mkdir(parents=True)
            path = dest / binary
            path.write_bytes(z.read(binary))
            path.chmod(0o755)
    print(f"OK {name}")
if expected:
    sys.exit("Unexpected checksum entries")
PY

for example in provider resource fields data-sources; do
  dir="$tmp/$example"
  mkdir -p "$dir"
  if [ "$example" = resource ]; then
    cp examples/provider/main.tf examples/resources/microcms_api/resource.tf "$dir/"
  else
    cp "examples/$example/"*.tf "$dir/"
  fi
  cp "$tmp/override.tf.json" "$dir/"
  echo "Validating $example"
  terraform -chdir="$dir" init -input=false -backend=false -plugin-dir="$tmp/mirror" -no-color >/dev/null
  terraform -chdir="$dir" validate -no-color
done
