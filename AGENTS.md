# Repository Instructions

## Shared Maintainer Skills

Before Crabbox work, read [shared skill installation](.agents/skills/AGENTS.md).

## Source comments

Omit explanatory comments in hand-written source. Express intent through names and types. Use a regression test for behavior that callers depend on.

When removing comments, preserve legal and third-party notices, machine directives, required documentation tags, and text that an external tool reads. Preserve runtime strings, docstrings, test fixtures, and generated or vendored code. Remove whitespace left by the deletion.

Keep `//go:build e2e` on the [Places integration tests](internal/places/e2e_test.go) and keep `-p` in the [ShellCheck bootstrap](scripts/bootstrap-shellcheck.sh) interpreter line. Bash uses that flag before the script can unset `BASH_ENV`.
