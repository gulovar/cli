# Gulovar CLI

Use Gulovar from the terminal on macOS, Linux and Windows.

Build the CLI with Go 1.27.5 or later.

```sh
go build -o gulovar ./cmd/gulovar
./gulovar --help
./gulovar version
```

## Contributing

Send a pull request against `main`. Keep it to one change and explain why
it's needed. Give the commit and pull request the same title, such as
`cli: show the installed version`. Add a test for each new behaviour.

```sh
go vet ./...
go test -race -shuffle=on ./...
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
