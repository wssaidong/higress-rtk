# Contributing to RTK

Thanks for your interest in contributing! Here's how to get started.

## Development Setup

```bash
git clone <repo-url>
cd higress-rtk
```

You need Docker installed for building. No local Go toolchain is required — tests run inside Docker if you use `make test-docker`.

## Development Workflow

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Make your changes
4. Ensure tests pass: `make test`
5. Run static analysis: `make vet`
6. Commit with a clear message (conventional commits preferred)
7. Push and open a Pull Request

## Running Tests

```bash
make test
```

Tests use Go's standard `testing` package with table-driven patterns. All filters have dedicated test coverage in `filters/filters_test.go`, and integration tests live in `core_test.go`.

## Adding a New Filter

1. Create a new file in `filters/` (e.g., `filters/myfilter.go`)
2. Implement: `func MyFilter(input string) string`
3. Add constants to `filters/constants.go`
4. Add detection logic in `autodetect.go`
5. Add tests in both `filters/filters_test.go` and `core_test.go`

## Code Style

- `gofmt` / `goimports` — no style debates
- Keep functions small (< 50 lines)
- No comments unless the WHY is non-obvious
- Table-driven tests for new test cases

## Reporting Issues

Open a GitHub issue with:

- What you expected
- What actually happened
- Steps to reproduce (config, request body, etc.)
- RTK log output if available

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
