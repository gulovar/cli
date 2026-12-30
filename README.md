# Gulovar CLI

The official command-line client for Gulovar.

## Install

Choose one method to build the CLI from source.

| Tool | Command |
| --- | --- |
| [Homebrew](https://github.com/gulovar/homebrew-tap) | `brew install --HEAD gulovar/tap/gulovar` |
| Go | `go install github.com/gulovar/cli/cmd/gulovar@latest` |
| mise | `mise use -g go:github.com/gulovar/cli/cmd/gulovar@main` |

Run `gulovar version` to check the installation.

## Ask a question

Run `gulovar wallet create` if you need a wallet. Back up your access
code and authenticator setup key separately. Neither can be recovered.

```sh
gulovar models
gulovar auth login
gulovar chat -m qwen3-32b 'Explain DNS in one sentence.'
```

Sign-in lasts one hour. Run `gulovar --help` for all commands.

[Contributing](CONTRIBUTING.md) · [GPL-3.0](LICENSE)
