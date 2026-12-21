#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
scratch="$(mktemp -d "${TMPDIR:-/tmp}/goplaces-bootstrap-cleanup.XXXXXX")"
trap 'rm -rf "$scratch"' EXIT

die() {
  echo "bootstrap cleanup test: $*" >&2
  exit 1
}

cat > "$scratch/curl" <<'EOF'
#!/bin/bash
set -euo pipefail
output=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --output) output=$2; shift 2 ;;
    *) shift ;;
  esac
done
/bin/cp "$BOOTSTRAP_TEST_ARCHIVE" "$output"
printf '200'
EOF
cat > "$scratch/uname" <<'EOF'
#!/bin/bash
[[ "$1" == -m ]]
printf 'arm64\n'
EOF
chmod 755 "$scratch/curl" "$scratch/uname"

readonly version=0.12.0
readonly member="shellcheck-v$version/shellcheck"
readonly destination="$scratch/shellcheck-install"

bootstrap() {
  local reported_version=$1
  local tree="$scratch/$reported_version"
  local archive="$tree.tar.gz"
  local size digest binary_digest
  mkdir -p "$tree/shellcheck-v$version"
  printf '#!/bin/bash\nprintf "version: %s\\n"\n' "$reported_version" > "$tree/$member"
  chmod 755 "$tree/$member"
  (cd "$tree" && /usr/bin/bsdtar -czf "$archive" "shellcheck-v$version")
  size=$(/usr/bin/stat -f '%z' "$archive")
  digest=$(/usr/bin/shasum -a 256 "$archive")
  binary_digest=$(/usr/bin/shasum -a 256 "$tree/$member")
  GOPLACES_SHELLCHECK_BOOTSTRAP_TEST_MODE=goplaces-shellcheck-bootstrap-test-v1 \
    CURL_BIN="$scratch/curl" UNAME_BIN="$scratch/uname" BOOTSTRAP_TEST_ARCHIVE="$archive" \
    EXPECTED_ARCHIVE_SIZE="$size" EXPECTED_ARCHIVE_SHA256="${digest%% *}" \
    EXPECTED_BINARY_SHA256="${binary_digest%% *}" \
    "$repo_root/scripts/bootstrap-shellcheck.sh" "$destination"
}

if bootstrap 0.0.0 >"$scratch/failure.out" 2>&1; then
  die "accepted the wrong extracted version"
fi
grep -q 'version mismatch' "$scratch/failure.out" || die "did not reach extracted version verification"
[[ ! -e "$destination" && ! -L "$destination" ]] || die "left an invalid installation that blocks retry"

bootstrap "$version" >"$scratch/success.out"
[[ -x "$destination/$member" ]] || die "retry did not install its executable"

if bootstrap 0.0.0 >"$scratch/existing.out" 2>&1; then
  die "accepted an existing destination"
fi
[[ -x "$destination/$member" ]] || die "removed an existing installation"
grep -q 'destination already exists' "$scratch/existing.out" || die "did not reject the existing destination"
for temporary in "$scratch/.goplaces-shellcheck."*; do
  [[ ! -e "$temporary" && ! -L "$temporary" ]] || die "leaked bootstrap scratch directories"
done
echo "ShellCheck bootstrap rejects invalid versions, retries successfully and preserves existing installs"
