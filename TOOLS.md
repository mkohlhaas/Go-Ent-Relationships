# Go Tool Management (Go 1.24+)

Modern Go (1.24+) has **first-class support for tool dependencies** — no more `tools.go` hacks, no more `GOPATH/bin` drift.

---

## The New Way: `go get -tool`

```bash
# Pin a tool version in go.mod
go get -tool entgo.io/ent/cmd/ent@latest
go get -tool github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go get -tool golang.org/x/tools/cmd/goimports@latest

# Clean up
go mod tidy
```

### What Happens

1. **`go.mod`** gets a `// +tool` directive:
   ```go
   module example.com/myproject

   go 1.24

   require (
       entgo.io/ent v0.14.7
   )

   // +tool
   require (
       entgo.io/ent/cmd/ent v0.14.7
       github.com/golangci/golangci-lint/cmd/golangci-lint v1.61.0
       golang.org/x/tools v0.23.0
   )
   ```

2. **Module cache** stores the compiled binary at that exact version.

3. **`go run -mod=mod`** runs the pinned version:
   ```bash
   go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
   go run -mod=mod golang.org/x/tools/cmd/goimports -w .
   ```

---

## Makefile Integration

```makefile
# Use module version via cache
ENTGEN    := $(GO) run -mod=mod entgo.io/ent/cmd/ent
GOIMPORTS := $(GO) run -mod=mod golang.org/x/tools/cmd/goimports
LINT      := $(GO) run -mod=mod github.com/golangci/golangci-lint/cmd/golangci-lint

generate:
	cd ./ent && $(ENTGEN) generate ./schema

fmt:
	$(GOIMPORTS) -w .

lint:
	$(LINT) run ./...
```

---

## Why This Works

| Feature | Go Version | Purpose |
|---------|------------|---------|
| `go get -tool` | 1.24+ | Declare tool deps separately from app deps |
| `// +tool` in go.mod | 1.24+ | Metadata for tool requirements |
| `go run -mod=mod` | 1.18+ | Force module-aware execution (bypass vendor/GOPATH) |
| Module cache | 1.11+ | Per-version binary caching |

---

## Comparison

| Approach | Reproducible | Zero Config | Fast (cached) | Standard |
|----------|--------------|-------------|---------------|----------|
| `go get -tool` + `go run -mod=mod` | ✅ | ✅ | ✅ | ✅ |
| `tools.go` + `go run` | ✅ | ❌ (hack) | ✅ | ❌ |
| `go install` + `$(GOPATH)/bin` | ❌ | ❌ | ✅ | ❌ |
| `go run` without `-mod=mod` | ❌ | ✅ | ✅ | ✅ |
| Vendored binaries | ✅ | ❌ | ✅ | ❌ |

---

## Migration from Old Patterns

### From `tools.go`
```bash
# Delete tools.go
rm tools.go

# Pin each tool
go get -tool entgo.io/ent/cmd/ent@latest
go get -tool golang.org/x/tools/cmd/goimports@latest
go mod tidy
```

### From Global `go install`
```bash
# No action needed — just use go run -mod=mod in Makefile/CI
# The module cache replaces GOPATH/bin
```

### From `go generate`
```makefile
# Old (in ent/generate.go):
//go:generate go run entgo.io/ent/cmd/ent generate ./schema

# New (in Makefile):
generate:
	cd ./ent && go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
```

---

## CI Example

```yaml
# .github/workflows/ci.yml
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'
          cache: true
      - run: make ci  # runs generate, fmt, vet, test-race
```

**No tool installation step needed** — `go run -mod=mod` pulls from cache.

---

## Common Tools to Pin

| Tool | Module Path |
|------|-------------|
| Ent generator | `entgo.io/ent/cmd/ent` |
| golangci-lint | `github.com/golangci/golangci-lint/cmd/golangci-lint` |
| goimports | `golang.org/x/tools/cmd/goimports` |
| mockgen | `go.uber.org/mock/mockgen` |
| stringer | `golang.org/x/tools/cmd/stringer` |
| protoc-gen-go | `google.golang.org/protobuf/cmd/protoc-gen-go` |
| govulncheck | `golang.org/x/vuln/cmd/govulncheck` |

---

## Gotchas

1. **Go 1.24 required** for `go get -tool`. On older Go, use `tools.go` pattern.

2. **`-mod=mod` is critical** — without it, `go run` may use vendor/ or GOPATH, ignoring your pinned version.

3. **First run is slow** — downloads and compiles. Subsequent runs use module cache (instant).

4. **Not for runtime deps** — only for build-time tools (generators, linters, formatters).

5. **Cross-compilation** — `GOOS=windows go run -mod=mod ...` works for tools that support it.

---

## Summary

```
go get -tool <module>@<version>   # Pin in go.mod
go run -mod=mod <module>          # Run at pinned version
```

That's it. Reproducible, standard, no hacks.
