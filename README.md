# Gulovar CLI

Chat with open-weight models from your terminal.

## Install

```sh
go install github.com/gulovar/cli/cmd/gulovar@latest
```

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
