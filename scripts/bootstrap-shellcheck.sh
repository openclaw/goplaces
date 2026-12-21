#!/bin/bash -p
set -euo pipefail
set +vx
unset BASH_ENV ENV CDPATH
export LC_ALL=C

readonly SHELLCHECK_VERSION=0.12.0
readonly RELEASE_ROOT="https://github.com/koalaman/shellcheck/releases/download/v${SHELLCHECK_VERSION}"
readonly TEST_MARKER=goplaces-shellcheck-bootstrap-test-v1

die() {
  echo "ShellCheck bootstrap: $*" >&2
  exit 1
}

[[ $# -eq 1 ]] || die "usage: $0 DEST_DIR"
destination=$1

test_mode=${GOPLACES_SHELLCHECK_BOOTSTRAP_TEST_MODE-}
case "$test_mode" in
  "")
    curl_bin=/usr/bin/curl
    tar_bin=/usr/bin/bsdtar
    shasum_bin=/usr/bin/shasum
    stat_bin=/usr/bin/stat
    uname_bin=/usr/bin/uname
    ;;
  "$TEST_MARKER")
    curl_bin=${CURL_BIN-}
    tar_bin=${TAR_BIN-/usr/bin/bsdtar}
    shasum_bin=${SHASUM_BIN-/usr/bin/shasum}
    stat_bin=${STAT_BIN-/usr/bin/stat}
    uname_bin=${UNAME_BIN-/usr/bin/uname}
    ;;
  *) die "invalid test mode" ;;
esac

for tool in "$curl_bin" "$tar_bin" "$shasum_bin" "$stat_bin" "$uname_bin"; do
  [[ "$tool" == /* && -f "$tool" && ! -L "$tool" && -x "$tool" ]] ||
    die "required pinned tool is unavailable: $tool"
done
[[ "$destination" == /* ]] || die "destination must be absolute"
[[ ! -e "$destination" && ! -L "$destination" ]] || die "destination already exists"
parent=$(/usr/bin/dirname "$destination")
[[ -d "$parent" && ! -L "$parent" ]] || die "destination parent must be a real directory"
parent=$(cd "$parent" && pwd -P)
destination="$parent/$(/usr/bin/basename "$destination")"

case "$($uname_bin -m)" in
  arm64)
    archive_name="shellcheck-v${SHELLCHECK_VERSION}.darwin.aarch64.tar.gz"
    expected_archive_size=9515534
    expected_archive_sha256=c014f7e5f766d68c9ce6f2cd322f8c2b7e531dc7ad7f008b30ec76b6d606a307
    expected_binary_sha256=ef0bab89fa35e41211ebbca73777ccfec91031cd117dab0b3749d0bef922d034
    ;;
  x86_64)
    archive_name="shellcheck-v${SHELLCHECK_VERSION}.darwin.x86_64.tar.gz"
    expected_archive_size=1903365
    expected_archive_sha256=5d7d970bb3b1f4bbc085bb832931732628969873df9e13678cd0204ab540fc65
    expected_binary_sha256=9db3d4aed426b000700145de91045c77ec277696074f83a7489709c8397d0c4b
    ;;
  *) die "unsupported macOS architecture" ;;
esac

if [[ "$test_mode" == "$TEST_MARKER" ]]; then
  expected_archive_size=${EXPECTED_ARCHIVE_SIZE-$expected_archive_size}
  expected_archive_sha256=${EXPECTED_ARCHIVE_SHA256-$expected_archive_sha256}
  expected_binary_sha256=${EXPECTED_BINARY_SHA256-$expected_binary_sha256}
fi
[[ "$expected_archive_size" =~ ^[1-9][0-9]*$ ]] || die "invalid archive size"
[[ "$expected_archive_sha256" =~ ^[0-9a-f]{64}$ ]] || die "invalid archive digest"
[[ "$expected_binary_sha256" =~ ^[0-9a-f]{64}$ ]] || die "invalid binary digest"

archive_url="${RELEASE_ROOT}/${archive_name}"
expected_member="shellcheck-v${SHELLCHECK_VERSION}/shellcheck"
scratch=$(/usr/bin/mktemp -d "$parent/.goplaces-shellcheck.XXXXXX")
destination_created=false
installation_verified=false
cleanup() {
  /bin/rm -rf "$scratch"
  if [[ "$destination_created" == true && "$installation_verified" == false ]]; then
    /bin/rm -rf "$destination"
  fi
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
archive="$scratch/$archive_name"
members="$scratch/members.txt"

status=$($curl_bin \
  --disable \
  --silent --show-error \
  --location \
  --max-redirs 5 \
  --retry 3 \
  --proto '=https' \
  --proto-redir '=https' \
  --tlsv1.2 \
  --output "$archive" \
  --write-out '%{http_code}' \
  "$archive_url") || die "download failed"
[[ "$status" == 200 ]] || die "download returned HTTP $status"
[[ "$($stat_bin -f '%z' "$archive")" == "$expected_archive_size" ]] || die "archive size mismatch"
archive_digest=$($shasum_bin -a 256 "$archive")
archive_digest=${archive_digest%% *}
[[ "$archive_digest" == "$expected_archive_sha256" ]] || die "archive digest mismatch"

$tar_bin -tzf "$archive" > "$members" || die "archive listing failed"
[[ -s "$members" ]] || die "archive is empty"
member_count=0
while IFS= read -r member; do
  [[ "$member" == "shellcheck-v${SHELLCHECK_VERSION}/"* ]] || die "archive has an unexpected root"
  [[ "$member" != /* && "$member" != ../* && "$member" != *'/../'* && "$member" != *'/..' ]] ||
    die "archive has an unsafe path"
  [[ "$member" == "$expected_member" ]] && member_count=$((member_count + 1))
done < "$members"
[[ "$member_count" -eq 1 ]] || die "archive must contain exactly one ShellCheck executable"

/bin/mkdir "$destination"
destination_created=true
$tar_bin -xzf "$archive" -C "$destination" --no-same-owner "$expected_member" || die "extraction failed"
binary="$destination/$expected_member"
[[ -f "$binary" && ! -L "$binary" && -x "$binary" ]] || die "extracted executable is invalid"
binary_digest=$($shasum_bin -a 256 "$binary")
binary_digest=${binary_digest%% *}
[[ "$binary_digest" == "$expected_binary_sha256" ]] || die "extracted executable digest mismatch"
version_output=$(/usr/bin/env -i PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C "$binary" --version)
[[ "$(/usr/bin/grep -Fxc "version: $SHELLCHECK_VERSION" <<<"$version_output")" -eq 1 ]] ||
  die "extracted executable version mismatch"

installation_verified=true
printf '%s\n' "$binary"
