# 0001. sticky is git's credential helper, with one global Active Profile

Status: accepted · Date: 2026-12-18

## Context
Pushing as different GitHub/GitLab accounts needs both the commit identity
(`user.name`/`user.email`) and the push credential to change together. The
machine previously used `credential.helper=store` plus `gh auth git-credential`
for github.com, which only knows one account at a time and does not cover GitLab.
Alternatives were per-Profile SSH keys with host aliases (requires rewriting
remote URLs per repo) or per-shell/per-repo scoping.

## Decision
- One Active Profile, global to the machine (not per shell, not per repo).
- Tokens live in the macOS Keychain, one entry per Profile.
- `sticky` is registered as the global git credential helper and answers with
  the Active Profile's token over HTTPS, for both GitHub and GitLab.
- Switching also rewrites global `user.name`/`user.email`.
- Existing credential-helper config is backed up before being replaced.

## Consequences
- No SSH keys or remote-URL rewriting; HTTPS remotes only.
- Every terminal sees a Switch immediately; two tabs cannot push as different
  Profiles at once.
- `gh` CLI's own login is no longer what git pushes with.
