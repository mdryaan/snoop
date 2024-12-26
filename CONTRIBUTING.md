# Contributing to snoop

Thank you for your interest in contributing to snoop!

## Prerequisites

- Go 1.22+
- `golangci-lint` (optional, for linting)
- `git`

## Getting Started

1. **Fork** the repository on GitHub.
2. **Clone** your fork locally:
   ```bash
   git clone https://github.com/<your-username>/snoop.git
   cd snoop
   ```
3. **Add upstream** remote:
   ```bash
   git remote add upstream https://github.com/mdryaan/snoop.git
   ```
4. **Install dependencies**:
   ```bash
   go mod tidy
   ```

## Branch Naming

| Type       | Pattern                        | Example                       |
|------------|--------------------------------|-------------------------------|
| Feature    | `feat/<short-description>`     | `feat/add-grpc-support`       |
| Bug fix    | `fix/<short-description>`      | `fix/body-truncation`         |
| Docs       | `docs/<short-description>`     | `docs/update-readme`          |
| Chore      | `chore/<short-description>`    | `chore/bump-dependencies`     |
| Test       | `test/<short-description>`     | `test/handler-edge-cases`     |

## Commit Message Format

Follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <short summary>

[optional body]

[optional footer(s)]
```

**Types:** `feat`, `fix`, `docs`, `test`, `chore`, `refactor`, `perf`

**Examples:**

```
feat(output): add YAML formatter

Adds a new YAMLFormatter that serializes CapturedRequest
as YAML for users who prefer that over JSON.

Closes #42
```

```
fix(server): prevent panic on empty body read
```

```
test(storage): add ring buffer overflow test cases
```

## Adding a New Output Formatter

Follow these steps to add a new output format (e.g., YAML):

1. **Create** `internal/output/yaml.go` with a struct implementing the `Formatter` interface:
   ```go
   type YAMLFormatter struct{}

   func (f *YAMLFormatter) Format(w io.Writer, cr *request.CapturedRequest) error {
       // implementation
   }
   ```

2. **Add** the new `Format` constant in `internal/output/formatter.go`:
   ```go
   const FormatYAML Format = "yaml"
   ```

3. **Register** it in the `New` factory function in `formatter.go`:
   ```go
   case FormatYAML:
       return &YAMLFormatter{}
   ```

4. **Add tests** in `internal/output/yaml_test.go` using table-driven tests with `testify/assert`.

5. **Update** the `--output` flag description in `cmd/serve.go`.

6. **Update** `README.md` to document the new format option.

## Running Tests

```bash
# Run all tests with coverage
make test

# Run a specific package
go test ./internal/output/... -v

# Run a specific test
go test ./internal/output/... -run TestYAMLFormatter -v
```

## Manual Testing

```bash
# Build and start snoop
make build
./bin/snoop serve --port 9000

# In another terminal, send a test request
curl -X POST http://localhost:9000/webhook \
  -H "Content-Type: application/json" \
  -d '{"event":"push","repo":"snoop"}'

# Test with --output json
./bin/snoop serve --port 9000 --output json

# Test replay
./bin/snoop replay --file testdata/requests/post_json.json \
  --target http://localhost:9000
```

## Pull Request Checklist

Before submitting a PR, ensure the following:

- [ ] All new code has corresponding tests
- [ ] `make test` passes with no failures
- [ ] `make fmt` has been run (no formatting changes)
- [ ] `make lint` passes (or lint issues are documented)
- [ ] New exported functions/types have godoc comments
- [ ] No `panic()` calls in library code
- [ ] `go.mod` and `go.sum` are up to date (`go mod tidy`)
- [ ] PR description explains the motivation and approach
- [ ] Breaking changes are documented in the PR description
