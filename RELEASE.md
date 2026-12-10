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
    assets --> attest["actions/attest signs each archive<br/>with the workflow's identity (Sigstore)"]
    attest --> proxy["pkg-go-dev job: requests vX.Y.Z<br/>from proxy.golang.org"]
    proxy --> pkgsite(["pkg.go.dev lists the version,<br/>go install …@latest gets it"])
```

## Versions

The commit types since the last release decide the next version, see [Conventional Commits](https://www.conventionalcommits.org/)

## Why GoReleaser runs in the same workflow

The `binaries` and `pkg-go-dev` jobs run after `release-please` in `release.yml`, only when it created a release.
No separate workflow has to react to the tag.

## Signed archives

The `binaries` job signs a [build provenance attestation](https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations) for every archive listed in `checksums.txt`.
There is no key to create, store or rotate: GitHub's OIDC token proves which repository, workflow and commit built the archive, Sigstore signs that statement, and GitHub keeps the attestation.
Anyone verifies a download with:

```sh
gh attestation verify github-funding_X.Y.Z_linux_amd64.tar.gz --repo edouard-lopez/github-funding
```

Releases up to 1.2.1 have none: an archive can only be attested while it is built.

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
