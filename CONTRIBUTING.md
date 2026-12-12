# Contributing

Thanks for helping improve free5gc-mcp. The project follows the conventions of the
[free5gc](https://github.com/free5gc/free5gc) NF repositories so that changes can move
between the two without rework.

## Before you start

- Open an issue first for new tools or behaviour changes, so the scope is agreed before code
  is written.
- Only expose operations that free5gc actually implements. Handlers that free5gc stubs with
  `501 Not Implemented` stay out of the tool list (see "Not exposed" in the README).
- Never report secrets, tokens or subscriber data from a real network in issues or logs.

## Development

Requirements: Go 1.26 (the module declares `go 1.26.2`, CI builds with the latest 1.26
patch release), Docker, and optionally minikube for the end-to-end test.

```bash
make build    # bin/free5gc-mcp
make test     # go test -race ./...
make lint     # golangci-lint v2.11.4 with free5gc's AMF .golangci.yml
```

Format with `golangci-lint fmt ./...` (gofmt, gofumpt, gci). Lines are limited to 120
characters.

### Adding or changing a tool

1. Add the tool to `internal/nf/<nf>/` next to the related service and register it in
   `register.go`.
2. Read required string arguments with `toolutil.RequireString`, escape path arguments with
   `url.PathEscape`, and return `toolutil.InvalidArgument` / `toolutil.Error` for failures.
3. Set all MCP annotations (`readOnlyHint`, `destructiveHint`, `idempotentHint`,
   `openWorldHint`). Anything that changes NF state must not be read-only, so that
   `MCP_READ_ONLY=true` removes it.
4. Add the expected SBI route to `internal/nf/<nf>/tools_test.go`; the shared harness in
   `internal/nf/nftest` then checks routing, escaping, required and blank arguments, the
   error payload and the annotations.
5. Update the tool reference in `README.md` and, if the tool needs data, the end-to-end test
   in `test/e2e/e2e.py` and, if it can be seeded through the SBI, the functional test in
   `test/e2e/functional.py`.
6. Run the end-to-end test against free5gc (`make e2e-images e2e`, see the README) for changes
   that affect SBI calls or OAuth2.

## Commit messages

Commit messages must follow [Conventional Commits](https://www.conventionalcommits.org/);
CI checks every commit of a pull request, as free5gc does.

```
<type>(<optional scope>): <summary in the imperative, lower case, no period>

<body: what changed and why, wrapped at 72 columns>

<trailers, e.g. Co-authored-by: Name <email>>
```

Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `revert`.
Scopes are package or NF names, e.g. `fix(sbi): …`, `feat(amf): …`, `docs(readme): …`.
Mark breaking changes with `!` (`feat(app)!: …`) and a `BREAKING CHANGE:` paragraph.

Keep one logical change per commit and make sure every commit builds and passes the tests.

## Pull requests

- Base pull requests on `main` and keep them focused.
- CI must be green: build, vet, race tests, golangci-lint, govulncheck/Grype and the
  commit message check.
- Fill in the pull request template, including how the change was tested.

## License

By contributing you agree that your contributions are licensed under the
[Apache License 2.0](LICENSE), the license of this project and of free5gc.
