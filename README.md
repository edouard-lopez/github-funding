# github-funding

Show a **Sponsor** button on every repository of a GitHub user or organization with a single `FUNDING.yml`.

GitHub reads a default `FUNDING.yml` from the owner's public `.github` repository.
It applies to every repository that has no `FUNDING.yml` of its own.
This tool finds those per-repository files, so you can remove the redundant ones.

You bring your own `FUNDING.yml`: the tool ships no default, so it never publishes someone else's accounts.
See GitHub's [FUNDING.yml format](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository).

## Install

Requires Go and an authenticated [`gh`](https://cli.github.com/) (`gh auth login`).

```sh
go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
```

## Usage

```sh
# Check your FUNDING.yml against GitHub's documented format
github-funding validate FUNDING.yml

# List every FUNDING.yml of an owner and compare it with the global one
github-funding list OWNER --diff                      # compares with OWNER/.github
github-funding list OWNER --global FUNDING.yml --diff # compares with your file

# Publish your file as the owner's global FUNDING.yml (preview, then apply)
github-funding apply OWNER --global FUNDING.yml
github-funding apply OWNER --global FUNDING.yml --yes
```

| Icon | Meaning |
| ---- | ------- |
| ✔ | identical to the global file: safe to remove |
| ⚠️ | differs from the global file: review the diff |
| 📦 | archived repository: skipped |
| 🔀 | fork: skipped unless `--forks` |

GitHub reads `FUNDING.yml` from the repository root, `.github/` and `docs/`: `list` checks all three.

## Agent skill

[`skills/github-funding/SKILL.md`](skills/github-funding/SKILL.md) follows the [Agent Skills](https://agentskills.io) format.
It walks you through validate → list → apply → remove, and asks before every change.

```sh
ln -s "$PWD/skills/github-funding" ~/.claude/skills/github-funding   # Claude Code
ln -s "$PWD/skills/github-funding" ~/.agents/skills/github-funding   # Codex, Mistral Vibe
```

Its test prompts live in `skills/github-funding/evals/`.

## Develop

```sh
go test ./...
```
