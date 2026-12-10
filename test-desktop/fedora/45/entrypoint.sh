#!/bin/bash
set -x
set -euo pipefail

# Inputs come from the action's `runs.env` (see _action-fedora.yml).
COPR_REPO="${COPR_REPO:-}"
REPO_FILE_URL="${REPO_FILE_URL:-}"
TARGET_PACKAGE="${TARGET_PACKAGE:-}"

if [ -z "$TARGET_PACKAGE" ]; then
    echo "Error: target-package is required" >&2
    exit 1
fi

if [ -z "$COPR_REPO" ] && [ -z "$REPO_FILE_URL" ]; then
    echo "Error: one of copr-repo or repo-file-url is required" >&2
    exit 1
fi

# Enable the repository
if [ -n "$COPR_REPO" ]; then
    dnf -y copr enable "$COPR_REPO"
fi

if [ -n "$REPO_FILE_URL" ]; then
    curl -fsSL -o /etc/yum.repos.d/regolith-test.repo "$REPO_FILE_URL"
    cat /etc/yum.repos.d/regolith-test.repo
fi

# Install target package
# shellcheck disable=SC2086
dnf -y --refresh install $TARGET_PACKAGE

# Verify the installed packages and the package database
# shellcheck disable=SC2086
rpm -q $TARGET_PACKAGE
# shellcheck disable=SC2086
rpm -V $TARGET_PACKAGE
dnf check
