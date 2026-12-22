#!/bin/bash

set -euo pipefail
IFS=$'\n\t'

# Reads tag names, one per line, on stdin and prints the highest stable
# release tag (vMAJOR.MINOR.PATCH). Pre-release tags such as v4.0.0-rc.2 and
# chart tags are ignored, and versions are compared numerically, so v4.0.10
# sorts above v4.0.9. Prints nothing if there is no stable release tag.
select_latest_version() {
  jq -R -s -r '
    split("\n")
    | map(select(test("^v[0-9]+\\.[0-9]+\\.[0-9]+$")))
    | sort_by(ltrimstr("v") | split(".") | map(tonumber))
    | last // empty
  '
}

main() {
  if [[ -z "${REGISTRY:-}" ]]; then
    echo "Error: REGISTRY is not set."
    exit 1
  fi

  if [[ -z "${REPOSITORY:-}" ]]; then
    echo "Error: REPOSITORY is not set."
    exit 1
  fi

  echo "Getting latest stable release tag using gh and the GitHub API"
  # --paginate: the tags endpoint returns 30 per page, and the repository has
  # far more tags than that (app, chart and pre-release tags).
  latest_version=$(gh api --paginate "/repos/${REPOSITORY}/tags?per_page=100" --jq '.[].name' |
    select_latest_version)
  echo "Latest Version: $latest_version"
  latest_version_from_releases=$(gh api "/repos/${REPOSITORY}/releases/latest" | jq -r '.tag_name')
  echo "Latest Version from Releases: $latest_version_from_releases"
  if [[ "$latest_version" != "$latest_version_from_releases" ]]; then
    echo "Warning: the latest stable tag ($latest_version) is not the release marked Latest ($latest_version_from_releases). Using the tag."
  fi
  # Github runner does not print empty echos. :(
  echo "-"

  echo "Finding the latest tag version and setting major, minor, patch and new_patch."
  if [[ ! $latest_version =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
    echo "Could not determine the latest tag version."
    exit 1
  fi

  major=${BASH_REMATCH[1]}
  echo "Major: $major"
  minor=${BASH_REMATCH[2]}
  echo "Minor: $minor"
  patch=${BASH_REMATCH[3]}
  echo "Old Patch: $patch"
  new_patch=$((patch + 1))
  echo "New Patch: $new_patch"

  tag_major="${REGISTRY}/${REPOSITORY}:${major}"
  tag_minor="${REGISTRY}/${REPOSITORY}:${major}.${minor}"
  tag_patch="${REGISTRY}/${REPOSITORY}:${major}.${minor}.${new_patch}"
  tag_old="${REGISTRY}/${REPOSITORY}:${major}.${minor}.${patch}"
  tag_latest="${REGISTRY}/${REPOSITORY}:latest"

  echo "TAG_MAJOR: $tag_major"
  echo "TAG_MAJOR=$tag_major" >>"$GITHUB_ENV"
  echo "TAG_MINOR: $tag_minor"
  echo "TAG_MINOR=$tag_minor" >>"$GITHUB_ENV"
  echo "TAG_PATCH: $tag_patch"
  echo "TAG_PATCH=$tag_patch" >>"$GITHUB_ENV"
  echo "TAG_LATEST: $tag_latest"
  echo "TAG_LATEST=$tag_latest" >>"$GITHUB_ENV"
  echo "TAG_OLD: $tag_old"
  echo "TAG_OLD=$tag_old" >>"$GITHUB_ENV"

  new_version="v${major}.${minor}.${new_patch}"
  echo "New Version: $new_version"
  echo "VERSION=$new_version" >>"$GITHUB_ENV"

}

if ! (return 0 2>/dev/null); then
  (main "$@")
fi
