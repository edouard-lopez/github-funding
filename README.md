# github-funding

[![Go Reference](https://pkg.go.dev/badge/github.com/edouard-lopez/github-funding.svg)](https://pkg.go.dev/github.com/edouard-lopez/github-funding)

> Show a **Sponsor** button on every repository of a GitHub user or organization with a single `FUNDING.yml`.

![banner: Fund your work. Build what Matters. (credit: GitHub)](https://github.githubassets.com/images/modules/site/social-cards/sponsors.png)

**:bulb: Did you know?**
> GitHub reads the `FUNDING.yml` and other [community health files][health] from the owner's public `.github` repository.
> It applies to every repository that has no `FUNDING.yml` of its own.

[health]: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file

`github-funding` finds those per-repository files, so you can remove the redundant ones and rely on a single source of truth! :tada:


* [Install](#install)
  * [With `go`](#with-go)
  * [Prebuilt binary](#prebuilt-binary)
* [Usage](#usage)
  * [Agent skill](#agent-skill)
  * [CLI Usage](#cli-usage)
    * [`validate` command](#validate-command)
    * [`list` command](#list-command)
      * [`list` flags](#list-flags)
    * [`apply` command](#apply-command)
      * [`apply` flags](#apply-flags)
    * [`remove` command](#remove-command)
      * [`remove` flags](#remove-flags)
    * [Shell completion](#shell-completion)
    * [Informational commands](#informational-commands)
      * [`version` command](#version-command)
      * [`help` command](#help-command)
* [Contributing](#contributing)
* [License MIT](#license-mit)

## Install

**requires**: an authenticated [`gh`](https://cli.github.com/) (`gh auth login`): the tool reaches GitHub through it and never handles tokens.

### With `go`

**requires**: Go `≥1.24`:

```sh
go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
```

<details>
<summary>Configure your <code>$PATH</code></summary>

The binary lands in `$(go env GOPATH)/bin` (usually `~/go/bin`): add that folder to your `PATH`, then check with `github-funding version`.

</details>

### Prebuilt binary

Download the archive for your system from the [latest release](https://github.com/edouard-lopez/github-funding/releases/latest): Linux, macOS or Windows, `amd64` or `arm64`.

<details>
<summary>With <code>gh</code>, for example on Linux amd64:</summary>

```sh
gh release download --repo edouard-lopez/github-funding --pattern '*linux_amd64.tar.gz' --pattern checksums.txt
sha256sum --check --ignore-missing checksums.txt
gh attestation verify github-funding_*_linux_amd64.tar.gz --repo edouard-lopez/github-funding  # releases after v1.2.1
tar -xzf github-funding_*_linux_amd64.tar.gz github-funding
sudo mv github-funding /usr/local/bin/
```

</details>

## Least privilege

`gh auth login` grants the `repo` scope: every repository you can push to becomes writable by any program that runs `gh`.
Give each run a [fine-grained personal access token][fine-grained-pat] instead, through the `GH_TOKEN` variable that `gh` reads before its stored login:

```sh
GH_TOKEN=github_pat_… github-funding list OWNER --global FUNDING.yml
```

| Command | Repository access | Permissions |
| ------- | ----------------- | ----------- |
| `validate` | none for a local file | none |
| `list` | All repositories (it lists them) | Metadata: read, Contents: read, Administration: read (Sponsor buttons) |
| `remove` | the repositories to clean | Metadata: read, Contents: read and write, Pull requests: read and write |
| `apply` | the `.github` repository | Metadata: read, Contents: read and write, Pull requests: read and write |
| `apply` when `.github` is missing | All repositories (to create it) | the `apply` ones, plus Administration: read and write |
| `apply --enable-sponsorships` or `--disable-sponsorships` | All repositories (it lists them) | Metadata: read, Administration: read and write |

- A fine-grained token covers **one owner**: create one per user or organization.
- Pick a **short expiration**, such as 7 days, and revoke the token once the run is done.
- An organization can require an owner to approve fine-grained tokens, or forbid them: check its settings first.
- Protect each default branch with a ruleset (require a pull request, block force pushes and deletion): this tool only opens pull requests, so a leaked token still cannot rewrite `main`.
- The sponsorships flags are the only ones that change a setting directly: a setting has no file to propose in a pull request. Give Administration write only to that run.

## Usage

> You provide your own `FUNDING.yml`: the tool **ships no default**, so it never publishes someone else's accounts. See GitHub's [FUNDING.yml format][funding].
 
Screenshots are available in [./docs/ directory](./docs/).

### Agent skill

[`skills/github-funding/SKILL.md`](skills/github-funding/SKILL.md) follows the [Agent Skills](https://agentskills.io) format.
It walks you through validate → list → apply → remove, and asks before every change.

Install it in Claude Code as a plugin, which also brings updates:

```
/plugin install github-funding --marketplace edouard-lopez/github-funding
```

Or install it for any agent (Codex, Cursor, Mistral Vibe…) with [skills.sh](https://skills.sh):

```sh
npx skills add edouard-lopez/github-funding
```

Its test prompts live in `skills/github-funding/evals/`.

### CLI Usage

```
github-funding <COMMAND> [OPTIONS]
```

`list`, `remove` and `apply` show a spinner with the time elapsed while they read GitHub, then end with the time spent, such as `⏱ list took 1m10s`.
Both go to stderr, the spinner only in a terminal, so piping the output stays clean.

#### `validate` command

> Validate your `FUNDING.yml` against GitHub's documented format

```sh
github-funding validate FUNDING.yml
github-funding validate https://example.com/FUNDING.yml
```

#### `list` command

> List every `FUNDING.yml` already present for an `<OWNER>` and compare it with the global one

```sh
github-funding list <OWNER> --diff                      # compares with <OWNER>/.github
github-funding list <OWNER> --funding FUNDING.yml --diff # compares with your file
```

It ends with the repositories whose Sponsor button is off, such as `🙈 Sponsor button off in 2 repositories: a, b`.

##### `list` flags

| flag | description |
| ---- | ----------- |
| `--funding FILE\|URL` | Compare with this file instead of the owner's `.github/FUNDING.yml`. |
| `--diff` | Print a diff under each differing file: red `-` lines the repository loses, green `+` lines the global file brings. |
| `--forks` | Compare forks instead of skipping them; they keep their 🔀 marker. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |

#### `apply` command

> Publish your `FUNDING.yml` and other [default community health files][health] to the owner's `.github` repository (preview, then apply)

```sh
github-funding apply <OWNER> --funding FUNDING.yml # dry-run
github-funding apply <OWNER> --funding FUNDING.yml --yes
github-funding apply <OWNER> --security SECURITY.md \
  --issue-template bug.yml --issue-template https://example.com/config.yml
```

Each file flag takes a local file or an http(s) URL. Give at least one, or a sponsorships flag.
`--funding` replaces `--global`, which still works in `list`, `apply` and `remove` but prints a deprecation warning.
Unchanged files are skipped; the others share one pull request.

A `FUNDING.yml` only fills the Sponsor button: GitHub shows it only in repositories whose **Sponsorships** setting is on (_Settings → General → Features_).
The setting is off by default, and GitHub offers no REST endpoint for it: `apply` uses the GraphQL `updateRepository` mutation.

```sh
github-funding apply <OWNER> --enable-sponsorships --all           # dry-run, every repository
github-funding apply <OWNER> <REPO>... --disable-sponsorships --yes # only the given repositories
```

It changes the setting directly, without a pull request, after publishing any file.
Archived repositories, forks and the `.github` repository are skipped.

##### `apply` flags

| flag | publishes |
| ---- | --------- |
| `--funding FILE\|URL` | `.github/FUNDING.yml`, after validating it |
| `--accessibility FILE\|URL` | `.github/ACCESSIBILITY.md` |
| `--code-of-conduct FILE\|URL` | `.github/CODE_OF_CONDUCT.md` |
| `--contributing FILE\|URL` | `.github/CONTRIBUTING.md` |
| `--security FILE\|URL` | `.github/SECURITY.md` |
| `--support FILE\|URL` | `.github/SUPPORT.md` |
| `--vulnerability-report FILE\|URL` | `.github/VULNERABILITY_REPORT.yml` |
| `--pull-request-template FILE\|URL` | `.github/pull_request_template.md` |
| `--issue-template FILE\|URL` | `.github/ISSUE_TEMPLATE/` under its file name, `config.yml` included (repeatable) |
| `--discussion-template FILE\|URL` | `.github/DISCUSSION_TEMPLATE/` under its file name (repeatable) |
| `--enable-sponsorships` | turns on the Sponsor button of `<REPO>...` or `--all` |
| `--disable-sponsorships` | turns off the Sponsor button of `<REPO>...` or `--all` |
| `--all` | with a sponsorships flag, targets every repository but archived ones and forks |
| `--forks` | with a sponsorships flag, targets forks too |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |
| `--yes` | Apply the changes; without it, this command only previews them. |

#### `remove` command

> Open one pull request per repository to delete its own `FUNDING.yml`, so the global one applies (preview, then apply)

```sh
github-funding remove <OWNER> --all              # dry-run, every removable file
github-funding remove <OWNER> <REPO>... --yes    # only the given repositories
```

##### `remove` flags

| flag | description |
| ---- | ----------- |
| `--funding FILE\|URL` | Compare with this file instead of the owner's `.github/FUNDING.yml`. |
| `--all` | Remove every `FUNDING.yml` that is not archived or a skipped fork. |
| `--forks` | Allow removing from forks. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |
| `--yes` | Apply the changes; without it, this command only previews them. |

#### Shell completion

`github-funding completion SHELL` prints a completion script for commands and flags, with their descriptions.
Load it in the current shell, or save it once so every new shell has it:

```sh
# bash (requires the bash-completion package)
source <(github-funding completion bash)
github-funding completion bash > ~/.local/share/bash-completion/completions/github-funding

# zsh (requires compinit in ~/.zshrc)
source <(github-funding completion zsh)
github-funding completion zsh > "${fpath[1]}/_github-funding"

# fish
github-funding completion fish | source
github-funding completion fish > ~/.config/fish/completions/github-funding.fish
```

Run `github-funding completion SHELL -h` for more options, including PowerShell.

#### Informational commands

##### `version` command

```sh
github-funding version
```

##### `help` command

> Print the commands and their descriptions. Alias `-h` and `--help`.

Use `github-funding COMMAND -h` to print usage, description, and flags for `validate`, `list`, `apply`, or `remove`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on contributing to this project, and [RELEASE.md](RELEASE.md) for how releases are made.

## License [MIT](LICENSE)

[health]: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file
[funding]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
[fine-grained-pat]: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens
