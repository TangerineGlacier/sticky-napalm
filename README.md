<p align="center">
  <img src="docs/images/logo.png" alt="sticky-napalm logo" width="128" height="128">
</p>

<h1 align="center">sticky-napalm</h1>

<p align="center">
  <b>One command to switch which GitHub or GitLab account your whole machine commits and pushes as.</b>
</p>

<p align="center">
  <img alt="Go 1.25+" src="https://img.shields.io/badge/go-1.25%2B-00ADD8?logo=go&logoColor=white">
  <img alt="macOS" src="https://img.shields.io/badge/platform-macOS-000000?logo=apple&logoColor=white">
  <img alt="GitHub" src="https://img.shields.io/badge/GitHub-supported-181717?logo=github&logoColor=white">
  <img alt="GitLab" src="https://img.shields.io/badge/GitLab-supported-FC6D26?logo=gitlab&logoColor=white">
  <img alt="Tokens in macOS Keychain" src="https://img.shields.io/badge/tokens-macOS%20Keychain-6E6E73?logo=apple&logoColor=white">
  <img alt="Built with Bubble Tea" src="https://img.shields.io/badge/TUI-Bubble%20Tea-AF5FFF">
  <img alt="zsh + Powerlevel10k" src="https://img.shields.io/badge/shell-zsh%20%2B%20Powerlevel10k-F15A24">
</p>

<p align="center">
  <img src="docs/images/picker.png" alt="The sticky Picker listing three profiles, with TangerineGlacier marked active" width="720">
</p>

---

`sticky` keeps a list of **Profiles**. A Profile is a named git identity: provider, host, username, commit name, commit email and an access token. One Profile is the **Active Profile**. Switching to another Profile changes, in one step:

- your global `user.name` and `user.email`, so new commits use the right identity, and
- the token git sends when you push over HTTPS, because `sticky` is registered as git's credential helper.

Tokens are kept in the macOS Keychain, never in a plain file. There are no SSH keys to manage and no remote URLs to rewrite.

## Contents

- [Requirements](#requirements)
- [Install](#install)
- [Quick start](#quick-start)
- [Using the Picker](#using-the-picker)
  - [Add a profile](#add-a-profile)
  - [Switch profiles](#switch-profiles)
  - [Edit a profile](#edit-a-profile)
  - [Delete a profile](#delete-a-profile)
- [Command reference](#command-reference)
- [Shell integration (`sticky init`)](#shell-integration-sticky-init)
- [Creating access tokens](#creating-access-tokens)
- [How it works](#how-it-works)
- [Where things are stored](#where-things-are-stored)
- [Uninstall](#uninstall)
- [Troubleshooting](#troubleshooting)
- [Development](#development)

## Requirements

| Needed | Why |
| --- | --- |
| **macOS** | Tokens are stored in the macOS Keychain. |
| **Go 1.25 or newer** | To build and install `sticky`. |
| **git** | `sticky` sets your global identity and acts as git's credential helper. |
| **HTTPS remotes** | The credential helper only answers for `https://` remotes. SSH remotes aren't affected. |
| zsh + [Powerlevel10k](https://github.com/romkatv/powerlevel10k) *(optional)* | Shows the Active Profile in your prompt and lets you pick a profile again when a push fails. |
| [`gh`](https://cli.github.com) *(optional)* | Lets you import your current `gh` login as your first Profile. |

## Install

```sh
go install github.com/TangerineGlacier/sticky-napalm/cmd/sticky@latest
```

This puts a `sticky` binary in `$(go env GOPATH)/bin`, usually `~/go/bin`. Make sure that directory is on your `PATH`.

Or build it from a clone:

```sh
git clone https://github.com/TangerineGlacier/sticky-napalm.git
cd sticky-napalm
go build -o ~/.local/bin/sticky ./cmd/sticky   # or any directory on your PATH
```

Check that it runs:

```sh
sticky --help
```

<img src="docs/images/help.png" alt="Output of sticky --help" width="720">

## Quick start

```sh
# 1. Make sticky git's credential helper and add the shell integration (backs up your files first)
sticky init
exec zsh

# 2. Add your profiles (opens the Picker; press a)
sticky

# 3. Switch whenever you need to
sticky Work
```

On the first run there are no profiles yet:

<img src="docs/images/first-run.png" alt="The Picker on first run, saying no profiles yet and to press a to add one" width="720">

If `gh` is logged in, the add form is pre-filled with that login and its token. You can also import it in one command:

```sh
sticky import-gh            # named after your GitHub login
sticky import-gh Personal   # or give it a name
```

## Using the Picker

Run `sticky` with no arguments to open the Picker.

| Key | Action |
| --- | --- |
| `↑` / `↓` (or `k` / `j`) | Move the cursor |
| `enter` | Switch to the selected profile and quit |
| `a` | Add a profile |
| `e` | Edit the selected profile |
| `d` | Delete the selected profile (asks to confirm) |
| `q` / `esc` | Quit |

The active profile is marked with a purple `●` and `(active)`. The cursor starts on it.

### Add a profile

Press `a`. Fill in the form, using `tab` / `↑` / `↓` to move between fields. On **Provider**, use `←` / `→` to toggle between GitHub and GitLab. The Host field follows the provider unless you've typed your own host, such as a self-hosted GitLab or GitHub Enterprise.

<img src="docs/images/add.png" alt="The add-profile form filled in for a GitLab profile" width="720">

Press `enter` on **Token** to save. Before anything is stored, `sticky` asks the provider's API who owns the token, and refuses to save if the owner isn't the username you entered:

<img src="docs/images/verify.png" alt="The form showing 'Checking token with gitlab.acme.io…'" width="720">

If no profile is active yet, the first one you add becomes active automatically.

| Field | Example | Notes |
| --- | --- | --- |
| Name | `Work` | Letters, digits, `.` `_` `-`; no spaces; up to 40 characters. Unique, ignoring case. |
| Provider | `github` / `gitlab` | |
| Host | `github.com`, `gitlab.acme.io` | A bare hostname, without `https://`. |
| Username | `t.glacier` | Must be the account that owns the token. |
| Commit name | `T. Glacier` | Written to `git config --global user.name` when this profile becomes active. |
| Commit email | `t.glacier@acme.io` | Written to `user.email`. |
| Token | `ghp_…` / `glpat-…` | Stored in the Keychain. See [Creating access tokens](#creating-access-tokens). |

### Switch profiles

Select a profile in the Picker and press `enter`, or switch directly:

```sh
sticky Work
```

<img src="docs/images/cli.png" alt="sticky list, sticky current and sticky Work, followed by git config showing the new email" width="720">

The switch applies to the whole machine: every terminal and every repo uses the new profile straight away.

### Edit a profile

Press `e` in the Picker, or open the edit form directly:

```sh
sticky edit Work
```

<img src="docs/images/edit.png" alt="The edit form pre-filled with the Work profile, editing the commit email" width="720">

- **Leave Token blank to keep the saved token.** Type a new token to replace it.
- The token is checked again only if you enter a new one or change the provider, host or username. Changing just the name, commit name or email saves without a network call.
- **Renaming** moves the Keychain token to the new name. If the profile was active, it stays active under the new name.
- If you edit the **active** profile, your global `user.name` and `user.email` are updated straight away.

### Delete a profile

Select it and press `d`, then `y` to confirm. Any other key cancels.

<img src="docs/images/delete.png" alt="The Picker asking 'Delete Side-project and its Keychain token? y/N'" width="720">

<img src="docs/images/deleted.png" alt="The Picker after deletion, showing 'Deleted Side-project and its Keychain token.'" width="720">

Deleting removes the profile and its Keychain token. If you delete the active profile, no profile is active until you pick one.

## Command reference

| Command | What it does |
| --- | --- |
| `sticky` | Open the Picker (switch, add, edit, delete). |
| `sticky <name>` | Switch to a profile directly. The name isn't case-sensitive. |
| `sticky edit <name>` | Open the edit form for a profile. |
| `sticky list` (or `ls`) | List profiles; `*` marks the active one. |
| `sticky current` | Print the active profile's name. Exits with status 1 if none is active. |
| `sticky import-gh [name]` | Add your current `gh` login as a profile, and make it active if none is. |
| `sticky init` | Set up git, zsh and Powerlevel10k (see below). Backs up your files first and is safe to run again. |
| `sticky --help` | Show usage. |

Commands used by the shell integration and by git:

| Command | What it does |
| --- | --- |
| `sticky credential get` | git credential helper: prints the active profile's username and token if the host matches. |
| `sticky pick` | Open the Picker; exits with status 0 only if you switched profiles. |

> A profile named the same as a command (for example `list` or `edit`) can't be switched to with `sticky <name>`. Use the Picker instead.

## Shell integration (`sticky init`)

```sh
sticky init
```

<img src="docs/images/init.png" alt="Output of sticky init: backups, credential helper, zshrc and p10k changes" width="720">

`sticky init`:

1. **Backs up** `~/.gitconfig`, `~/.zshrc` and `~/.p10k.zsh` to `~/.config/sticky/backup/<timestamp>/`.
2. **Makes `sticky` git's only global credential helper.** It removes any existing helpers (such as `osxkeychain`, `store` or `gh auth git-credential`) so that nothing else answers with a different account.
3. **Writes `~/.config/sticky/sticky.zsh`** and sources it from `~/.zshrc`.
4. **Adds a `sticky` segment** to `POWERLEVEL9K_RIGHT_PROMPT_ELEMENTS` in `~/.p10k.zsh`, just before `virtualenv`. Inside a git repo, it shows the active profile in purple with a GitHub or GitLab icon.

Open a new terminal (or run `exec zsh`) afterwards.

### Pick again when a push fails

The zsh integration wraps `git push`. If a push fails because of authentication or permissions, for example because the repo belongs to a different account, `sticky` offers the Picker. Choose the right profile and the push is retried; press `q` to give up.

<img src="docs/images/push-retry.png" alt="A git push denied with 403, followed by sticky offering the Picker to retry as another profile" width="720">

## Creating access tokens

**GitHub** (github.com → *Settings → Developer settings → Personal access tokens*)
- *Fine-grained:* give access to the repos you need, with **Contents: Read and write**.
- *Classic:* the **`repo`** scope.
- For GitHub Enterprise, set **Host** to your server, such as `github.acme.io`. The token is checked against `https://<host>/api/v3/user`.

**GitLab** (*User settings → Access tokens*)
- Scopes **`read_user`** (so `sticky` can check who owns the token) and **`write_repository`** (to push). `api` covers both.
- For self-hosted GitLab, set **Host** to your server. The token is checked against `https://<host>/api/v4/user`.

## How it works

```
             sticky Work
                  │
   ┌──────────────┴────────────────┐
   ▼                               ▼
git config --global          ~/.config/sticky/active
  user.name / user.email       "Work\ngitlab"
                                   │
         git push ──► credential helper: sticky credential get
                                   │
                    host matches the active profile's host?
                         yes ──► token from the Keychain
                         no  ──► (nothing; git reports an auth failure)
```

- There is exactly **one Active Profile for the whole machine**. It isn't set per shell or per repo, so two terminals can't push as different profiles at the same time.
- The credential helper only answers for **HTTPS** and only for the **active profile's host**. Anything else gets no answer, so you never push as the wrong account by accident.
- `gh`'s own login is no longer what git pushes with.

The reasons for these choices are in [docs/adr/0001-sticky-is-the-git-credential-helper.md](docs/adr/0001-sticky-is-the-git-credential-helper.md). The terms used here are defined in [GLOSSARY.md](GLOSSARY.md).

## Where things are stored

| What | Where |
| --- | --- |
| Profiles (without tokens) | `~/.config/sticky/profiles.json` (or `$XDG_CONFIG_HOME/sticky/`) |
| Active profile | `~/.config/sticky/active`: name on line 1, provider on line 2 |
| Tokens | macOS Keychain, service `sticky-napalm`, account = profile name |
| Shell integration | `~/.config/sticky/sticky.zsh` |
| Backups from `sticky init` | `~/.config/sticky/backup/<timestamp>/` |

## Uninstall

```sh
# 1. Restore the files sticky init backed up (pick the oldest backup)
ls ~/.config/sticky/backup/
cp ~/.config/sticky/backup/<timestamp>/.gitconfig ~/.gitconfig   # repeat for .zshrc, .p10k.zsh

# 2. Delete each profile in the Picker (this also removes its Keychain token)
sticky        # d, y for each profile

# 3. Remove the config and the binary
rm -rf ~/.config/sticky
rm "$(command -v sticky)"
```

If you'd rather not restore old files, remove the credential helper with `git config --global --unset-all credential.helper` and delete the `sticky-napalm` lines from `~/.zshrc` and `~/.p10k.zsh`.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| `token belongs to "x", not "y"` | The token is for a different account. Fix the Username, or use that account's token. |
| `<host> rejected the token (401)` | The token is expired, revoked or mistyped. Create a new one and paste it in with `sticky edit <name>`. |
| Push fails with 403 / "permission denied" | The active profile has no access to that repo. Switch with `sticky <name>`; with the zsh integration, the Picker opens for you. |
| git asks for a username/password | The remote's host isn't the active profile's host, or no profile is active. Check `sticky current` and `git remote -v`. |
| Prompt segment doesn't appear | Run `exec zsh`. It only shows inside git repos. If `~/.p10k.zsh` had no right-prompt list, add `sticky` to `POWERLEVEL9K_RIGHT_PROMPT_ELEMENTS` yourself. |
| `sticky: command not found` | Add `$(go env GOPATH)/bin` to your `PATH`. |

## Development

```sh
go build ./...          # build
go test ./...           # tests use a mock Keychain and a temporary config dir
go vet ./...
go run ./cmd/sticky     # run the Picker from source
```

Layout:

```
cmd/sticky/          CLI entry point and command dispatch
internal/store/      profiles.json, active file, Keychain tokens
internal/tui/        the Picker (Bubble Tea)
internal/gitident/   switching git identity + the credential helper
internal/verify/     checks a token's owner against the GitHub/GitLab API
internal/setup/      `sticky init` and the embedded zsh integration
docs/adr/            architecture decision records
```

<!--
Suggested GitHub topics (repo → About → ⚙︎ → Topics):
git, github, gitlab, cli, tui, bubbletea, golang, macos, keychain,
credential-helper, git-identity, multiple-accounts, zsh, powerlevel10k
-->
