# Release process

Releases are automated from [Conventional Commits](https://www.conventionalcommits.org/) by [`.github/workflows/release.yml`](.github/workflows/release.yml).
A maintainer's only manual step is merging the release pull request.

```mermaid
flowchart TD
    merge["Pull request merged into main<br/>(Conventional Commits)"] --> please["release-please job"]
    please --> releasable{"feat, fix or breaking<br/>commits since the last tag?"}
    releasable -- no --> done(["Nothing to release"])
    releasable -- yes --> pr["Release PR opened or updated:<br/>next version + CHANGELOG.md"]
    pr --> review["Maintainer merges the release PR"]
    review -- "push to main reruns the workflow" --> tag["release-please tags vX.Y.Z<br/>and publishes the GitHub release"]
    tag --> binaries["binaries job: GoReleaser builds<br/>Linux, macOS, Windows × amd64, arm64<br/>+ checksums.txt"]
    binaries --> assets["Archives attached to the GitHub release"]
    assets --> proxy["pkg-go-dev job: requests vX.Y.Z<br/>from proxy.golang.org"]
    proxy --> pkgsite(["pkg.go.dev lists the version,<br/>go install …@latest gets it"])
```

## Versions

The commit types since the last release decide the next version:

| Commit | Bump | Example |
| ------ | ---- | ------- |
| `fix:` | patch | 1.0.0 → 1.0.1 |
| `feat:` | minor | 1.0.0 → 1.1.0 |
| `feat!:` or a `BREAKING CHANGE:` footer | major | 1.0.0 → 2.0.0 |

Other types (`docs:`, `ci:`, `refactor:`, …) appear in no release on their own.

## Why GoReleaser runs in the same workflow

A tag pushed with the workflow's `GITHUB_TOKEN` triggers no other workflow.
So the `binaries` and `pkg-go-dev` jobs run after `release-please` in `release.yml`, only when it created a release, instead of in a workflow triggered by the tag.

## Requirements

- In the repository settings, **Actions › General › Allow GitHub Actions to create and approve pull requests** must be on, or release-please cannot open its pull request.
- `release-please-config.json` and `.release-please-manifest.json` hold the configuration and the current version. Edit the manifest only to correct the version by hand.

## Try a build locally

```sh
goreleaser release --snapshot --clean   # builds into dist/, publishes nothing
```
