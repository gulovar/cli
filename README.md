# Gulovar CLI

Ask an open-weight model a question from the terminal. Use a short
model name for a quick question or pipe in a file to keep the prompt
out of your shell history.

## Install

Download the archive for your system from [GitHub Releases](https://github.com/gulovar/cli/releases).
Choose `amd64` for Intel and AMD processors or `arm64` for Apple silicon
and other 64-bit ARM processors.

| System | File |
| --- | --- |
| macOS | `darwin` tar.gz |
| Windows | `windows` zip |
| Linux | `linux` tar.gz |
| FreeBSD, OpenBSD, NetBSD | `freebsd`, `openbsd`, or `netbsd` tar.gz |

Verify the archive against the release's `checksums.txt`. Extract
`gulovar` (on Windows, `gulovar.exe`) to a directory on your PATH.
Run `gulovar version` to check the installation.

With Go 1.27.5 or later, you can also build from a checkout.

```sh
go install ./cmd/gulovar
gulovar --help
```

## Sign in

Set the server address before your first sign-in. For the local development
server, run the following in a POSIX shell.

```sh
export GULOVAR_BASE_URL=http://localhost:5173/v1
gulovar auth login
gulovar auth status
```

In PowerShell, set `$env:GULOVAR_BASE_URL = 'http://localhost:5173/v1'`.
Remote servers require HTTPS. Enter your wallet access code and a fresh
six-digit authenticator code at the hidden prompts.

The CLI saves the server address and expiry in `~/.gulovar/session.json` and
the one-hour key in `~/.gulovar/api-key`. Keep your home directory private.
Only `gulovar api-key` prints the saved key. Anyone with it can spend credit.

`gulovar auth logout` removes both files. Other copies of the key work
until expiry or until you end all API keys in the web wallet.

## Wallets

Set `GULOVAR_BASE_URL` first. Run `gulovar wallet create` in a private
terminal. Save the access code and authenticator setup key separately,
then enter the six-digit code from your authenticator app. Both secrets
appear in terminal scrollback. You have 15 minutes to finish setup.
Wait for a new code and sign in to check your backup before adding credit.

`gulovar wallet delete` asks for both factors and a typed confirmation.
Deletion permanently removes all remaining credit and ends every API key
for that wallet. The CLI cannot tell which wallet owns a local sign-in.
If you deleted that wallet, run `gulovar auth logout` too.

## Ask a model

`gulovar models` is free and works before sign-in. In a terminal it shows
short names next to model IDs. In a pipe it prints one full ID per line.

```sh
gulovar models
gulovar chat -m qwen3-32b 'Explain DNS in one sentence.'
gulovar chat -m Qwen/Qwen3-32B -n 512 < question.txt
```

A reply defaults to 256 tokens. Set `-n` between 1 and 8192. The encoded
request can be up to 256 KiB. For private questions, use standard input
to keep the text out of shell history. The CLI saves no chat history.

Use `--json` with `models` or `chat` to print the full response.
`chat --dry-run` prints the request without sending the question.
A short name needs a catalogue lookup. A full ID works offline.

Set `GULOVAR_API_KEY` to override the saved key for chat. The environment
key goes to the configured server. A saved key only goes to its issuer.

## Contributing

Send a pull request against `main`. Keep it to one change and explain why
it's needed. Give the commit and pull request the same title, such as
`cli: show the installed version`. Add a test for each new behaviour.

```sh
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

## License

Copyright Gulovar 2026. Distributed under the [GNU General Public License,
version 3 only](LICENSE) (GPL-3.0-only).
