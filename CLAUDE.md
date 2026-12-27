# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

A CLI that generates Go structs from GraphQL schemas, usually run through `go generate`. `README.md` documents the flags, the YAML config and the Git schema syntax.

## Commands

```bash
go build . ./internal/...        # build the tool
go test ./internal/...           # unit tests, no network needed
go test ./internal/readers -run 'TestNewGitReader_Hash$' -v   # single test
go vet . ./internal/...

# run the generator (stdout unless -out is given)
go run . -schemas examples/local-schema/schema.graphql -packageName pkg
```

`go build ./...` and `go test ./...` fail on a clean checkout because the examples use generated `models.go` files, which are gitignored. Generate them first:

```bash
go generate ./examples/...   # git-schema clones a GitHub repo
```

CI (`.github/workflows/go.yml`, Go 1.26 and latest) runs this before building and testing.

## Architecture

The pipeline is wired in `main.go`:

1. **Config.** Flags or a YAML file (`-config`) both become `internal.Config`: one list of input schemas and several outputs, each with its own package name and entity filter. With `-config`, the other flags are ignored. Under `go generate`, `$GOPACKAGE` supplies the package name.
2. **Read** (`internal/readers`). `DiscoverReader` treats any path containing `:` as a Git URL and everything else as a local file. The Git reader clones into memory, and takes `@branch-or-tag` or `#commit` suffixes (default: the remote's HEAD).
3. **Parse** (`internal/schema.go`). All inputs are parsed together with gqlparser's `validator.Prelude` into one `ast.SchemaDocument`, then validated.
4. **Generate** (`internal/generator.go`). Emits Go source as text into an `Outputer` (`internal/io.go`), which buffers it and runs `go/format` on `Close`. Files are written only if formatting succeeds; with no `-out` the result goes to stdout.

Generator behavior that is easy to miss:

- Enums are renamed with an `Enum` prefix, and their constants are `Enum<Name><VALUE>`.
- An entity filter is expanded to its transitive dependencies (`resolveEntityDependencies`). A requested name that produces no declaration is an error.
- `Query`, `Mutation` and gqlparser's built-in prelude types are always skipped.
- A union becomes a struct with `TypeName` plus every member struct embedded.
- Nullable fields and nullable list elements become pointers. Lists themselves never do.
- Built-in scalars are mapped by `GQLTypesToGoTypes`; custom scalars become `interface{}` aliases. An interface becomes a struct holding only its own fields.
- A union embeds its members and redeclares their shared fields on the outer struct (`sharedUnionFields`), since `encoding/json` drops names found in two embedded structs.

## Known traps

- Relative paths in a YAML config resolve against the working directory, not the config file's directory.
