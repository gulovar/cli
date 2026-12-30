# Gulovar CLI

The official command-line client for Gulovar.

## Install

### [Homebrew](https://github.com/gulovar/homebrew-tap)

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

## FAQ

<details>
<summary>Do I need a wallet to see the models?</summary>

No. Run `gulovar models` to see short names and full IDs. Both work with
`-m`. Use `gulovar models --json` for the full catalogue.

</details>

<details>
<summary>How do I keep a question out of my shell history?</summary>

Put the question in a file and pass it on standard input.

```sh
gulovar chat -m qwen3-32b < question.txt
```

The CLI saves no chat history. The file stays on your computer.

</details>

<details>
<summary>Why did the answer stop mid-sentence?</summary>

Replies default to 256 tokens. Use `-n` to raise the limit to as many as
8,192 tokens.

```sh
gulovar chat -m qwen3-32b -n 1024 'Walk me through a DNS lookup.'
```

</details>

<details>
<summary>Why did my editor stop working after an hour?</summary>

Run `gulovar auth login` again, then restart your editor. If it reads
`GULOVAR_API_KEY`, refresh that variable with the output of `gulovar api-key`.
Anyone with the key can spend your credit until it expires.

</details>

<details>
<summary>What does logout remove?</summary>

`gulovar auth logout` removes the saved sign-in from `~/.gulovar`. Other
copies of the key still work until expiry or revocation. To permanently
delete the wallet and all remaining credit, use `gulovar wallet delete`.

</details>

<details>
<summary>How do I use another gateway?</summary>

Set `GULOVAR_BASE_URL` before signing in to override
`https://api.gulovar.com/v1`. Remote gateways require HTTPS.
You can use HTTP for a local gateway, such as `http://localhost:5173/v1`.

</details>

[Contributing](CONTRIBUTING.md) · [GPL-3.0](LICENSE)
