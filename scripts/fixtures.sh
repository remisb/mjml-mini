#!/usr/bin/env bash
# Regenerates testdata/*.official.html: each testdata/*.mjml compiled by the
# official MJML command-line tool, the oracle the fidelity test compares
# mjml-mini's output with.
#
#   scripts/fixtures.sh            # rewrite every .official.html
#   scripts/fixtures.sh --check    # fail if any would change (CI)
#
# Needs Node. The MJML version is pinned; changing it means reviewing every
# fixture's diff and the templates in internal/render.
set -euo pipefail
cd "$(dirname "$0")/.."

MJML_VERSION=4.15.3
check=false
[ "${1:-}" = "--check" ] && check=true

out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

# Install once instead of letting npx resolve the package for every file.
npm install --silent --no-audit --no-fund --ignore-scripts --prefix "$out/npm" "mjml@$MJML_VERSION" >/dev/null
mjml="$out/npm/node_modules/.bin/mjml"

status=0
# An oracle whose fixture is gone is stale.
for f in testdata/*.official.html; do
	[ -e "$f" ] || continue
	if [ ! -e "testdata/$(basename "$f" .official.html).mjml" ]; then
		if $check; then
			echo "$f has no fixture; remove it"
			status=1
		else
			rm "$f"
		fi
	fi
done
for f in testdata/*.mjml; do
	name=$(basename "$f" .mjml)
	# Strict validation: a fixture MJML itself would warn about is a bad
	# fixture. No beautify: the raw output is what mjml-mini reproduces.
	# Comments are kept, MJML's default.
	"$mjml" "$f" -o "$out/$name.official.html" --config.beautify false --config.validationLevel strict
	if $check; then
		if ! cmp -s "$out/$name.official.html" "testdata/$name.official.html"; then
			echo "testdata/$name.official.html is out of date; run scripts/fixtures.sh"
			status=1
		fi
	else
		cp "$out/$name.official.html" "testdata/$name.official.html"
	fi
done
exit $status
