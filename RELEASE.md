# Release process

Releases are automated from [Conventional Commits](https://www.conventionalcommits.org/) by [`.github/workflows/release.yml`](.github/workflows/release.yml).
A maintainer's only manual step is merging the release pull request.

```mermaid
flowchart TD
    merge["Pull request merged into main<br/>(Conventional Commits)"] --> please["release-please job"]
    please --> releasable{"feat, fix or breaking<br/>commits since the last tag?"}
    releasable -- no --> done(["Nothing to release"])
    releasable -- yes --> pr["Release PR opened or updated:<br/>next version + CHANGELOG.md"]
    pr --> review["Release PR merges itself<br/>once CI passes"]
    review -- "push to main reruns the workflow" --> tag["release-please tags vX.Y.Z<br/>and publishes the GitHub release"]
    tag --> binaries["binaries job: GoReleaser builds<br/>Linux, macOS, Windows × amd64, arm64<br/>+ checksums.txt"]
    binaries --> assets["Archives attached to the GitHub release"]
    assets --> proxy["pkg-go-dev job: requests vX.Y.Z<br/>from proxy.golang.org"]
    proxy --> pkgsite(["pkg.go.dev lists the version,<br/>go install …@latest gets it"])
```

## Versions

The commit types since the last release decide the next version, see [Conventional Commits](https://www.conventionalcommits.org/)

## Why GoReleaser runs in the same workflow

The `binaries` and `pkg-go-dev` jobs run after `release-please` in `release.yml`, only when it created a release.
No separate workflow has to react to the tag.

## Requirements

- release-please acts as a GitHub App, so the release PR's checks run without approval. Pull requests opened with the built-in `GITHUB_TOKEN` wait for a maintainer to approve their workflow runs.
  - The App needs **Contents** and **Pull requests** read and write, and must be installed on this repository.
  - The repository secrets `RELEASE_APP_ID` and `RELEASE_APP_PRIVATE_KEY` hold its ID and private key.
- The release PR merges itself once `test`, `lint` and `vulnerabilities` pass: the workflow enables auto-merge on it.
  - This needs **Allow auto-merge** in the repository settings, and the **Protect main branch** ruleset requiring those three checks. Without them, the PR would merge before CI.
  - To hold one release back, click **Disable auto-merge** on its PR.
- `release-please-config.json` and `.release-please-manifest.json` hold the configuration and the current version. Edit the manifest only to correct the version by hand.

## Try a build locally

```sh
goreleaser release --snapshot --clean   # builds into dist/, publishes nothing
```
