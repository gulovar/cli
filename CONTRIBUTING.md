# Contributing to the Gulovar CLI

Send a pull request against `main`. Keep it to one change and explain why
it's needed. Give the commit and pull request the same title, such as
`cli: show the installed version`. Add a test for each new behaviour.

## Build and test

Use the Go version in [go.mod](go.mod). Run the following from the repository root.

```sh
go build ./cmd/gulovar
go vet ./...
go test -race -shuffle=on ./...
```

With GNU Make and a POSIX shell, run `make` to build the local binary,
`make check` to check formatting and dependencies and run vet, and
`make test` to run the race detector. Run `make help` for all targets.
`make snapshot` requires GoReleaser v2 and replaces the local `dist/`
directory with unsigned archives. It never tags or publishes a release.

## Releases

A version tag such as `v0.1.0` on the current `main` commit starts the
[release workflow](.github/workflows/release.yaml). It tests the archives,
signs the checksums with Cosign and attaches build provenance to a draft.
Review the draft before publishing. To verify a downloaded archive, set
`tag` and `archive` to the release tag and local filename, then run

```sh
gh attestation verify "$archive" --repo gulovar/cli \
  --source-ref "refs/tags/$tag" \
  --signer-workflow gulovar/cli/.github/workflows/release.yaml
```
