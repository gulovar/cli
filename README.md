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
