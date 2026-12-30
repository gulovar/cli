# Gulovar CLI

The official command-line client for [Gulovar](https://gulovar.com).

Use `gulovar` to manage your wallet, list available models, and send prompts
to the Gulovar API. The CLI reads prompts from the command line or standard
input and can write the full API response as JSON.

## Status

Gulovar is in closed beta. To request access, email
[beta@gulovar.com](mailto:beta@gulovar.com). Until the first release, the
installation commands below build the CLI from source.

## Installation

The CLI builds for macOS, Linux, Windows, FreeBSD, OpenBSD, and NetBSD on
AMD64 and ARM64. Building from source requires Go 1.27.5 or later.

### Homebrew

```sh
brew install --HEAD gulovar/tap/gulovar
```

### Go

```sh
go install github.com/gulovar/cli/cmd/gulovar@latest
```

### mise

```sh
mise use -g go:github.com/gulovar/cli/cmd/gulovar@main
```

Run `gulovar version` to verify the installation.

## Getting Started

The CLI connects to `https://api.gulovar.com/v1` by default. If you received
a different endpoint with your beta invitation, set `GULOVAR_BASE_URL` to
that address before signing in.

You can list models without signing in. In a terminal, the first column
shows the short name you can pass to `gulovar chat`.

```sh
gulovar models
```

If you need a wallet, run `gulovar wallet create`. Back up your access code
and authenticator setup key separately. Neither can be recovered.

Sign in with your wallet access code and a fresh six-digit code from your
authenticator app. The CLI saves a one-hour API key in `~/.gulovar`.

```sh
gulovar auth login
gulovar chat -m qwen3-32b 'Explain DNS in one sentence.'
```

To use the CLI in a script, read the prompt from a file and write the
response, including token usage, as JSON.

```sh
gulovar chat -m qwen3-32b --json < question.txt > response.json
```

## Documentation

See the [CLI guide](https://gulovar.com/docs/cli) for more examples.
Run `gulovar --help` to list commands or `gulovar chat --help` to see all
chat options.

## Contributing

See the [contributing guide](CONTRIBUTING.md) for instructions on building
and testing the CLI and submitting pull requests.

## License

The Gulovar CLI is licensed under the
[GNU General Public License, version 3](LICENSE).
