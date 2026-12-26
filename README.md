# restc

A compiler for a compact REST API schema language. You describe your API once in `.rsl` files. restc checks it and turns it into a typed model, and plugins generate servers and SDKs from that model.

restc replaces verbose OpenAPI documents with a schema that is short to write and strict to check.

> **Status:** pre-release (0.x). The language, the model and the plugin protocol may change between minor versions.

## Why restc

- **Compact schema.** Resources, endpoints, messages, unions, errors, security and middleware are first-class declarations. Paths, effective security and merged errors are derived for you.
- **Strict checker.** Naming, types, paths, security, validations and unused declarations are checked together across all files. Every diagnostic has a position and a stable rule.
- **Pluggable generation.** Generators are separate executables named `restc-gen-<id>` found on your `PATH`, and they talk to restc over a small JSON protocol. You can write your own.
- **Reproducible output.** Generated files are deterministic, and only files that changed are written. `restc build --check` fails when generated code is out of date, so it works in CI.

## Install

```sh
go install github.com/chrubit/restc/cmd/restc@latest
```

Generators are installed separately. The repository includes a reference plugin used for testing:

```sh
go install github.com/chrubit/restc/cmd/restc-gen-echo@latest
restc plugin list
```

Check the installed version with `restc version`.

## A taste of the language

Save this as `hello/greeter.rsl`:

```rsl
// The greeting service
service Greeter {
    title: "Greeter API"
    version: "1.0.0"
    restc: "0.1.0"
}

// Greeting messages
resource Messages {
    base: "/messages"

    // Create a message
    //
    // Stores a new greeting and returns its identifier.
    post Create(CreateMessageRequest) returns (CreateMessageResponse) {
        access: public
    }
}

// The greeting to store.
message CreateMessageRequest {
    // The greeting text.
    string text!
}

// The stored greeting.
message CreateMessageResponse {
    // The identifier of the new message.
    string id!

    // When the message was created.
    timestamp created_at!
}
```

Then check it and print the model:

```sh
restc check --dir hello --strict
restc model --dir hello --format json
```

A larger example, with security, middleware, validations and errors, lives in [`api/v1/greeter`](api/v1/greeter). Read [`api/CONVENTIONS.md`](api/CONVENTIONS.md) for the recommended project layout.

## Commands

| Command             | Purpose                                       |
| ------------------- | --------------------------------------------- |
| `restc check`       | Parse and check a schema directory.           |
| `restc model`       | Print the checked model as JSON.              |
| `restc inspect`     | Explore a checked schema.                     |
| `restc ast`         | Dump the syntax tree.                         |
| `restc tokenize`    | Dump the tokens.                              |
| `restc build`       | Run generator plugins and write their output. |
| `restc plugin list` | List the generators found on `PATH`.          |
| `restc version`     | Print the compiler version.                   |

[`docs/inspect.md`](docs/inspect.md) describes what `restc inspect` can answer.

Every command that prints structured data accepts `--format text|json`. Run `restc help <command>` for the flags.

### Exit codes

| Code | Meaning                                                                    |
| ---- | -------------------------------------------------------------------------- |
| 0    | Success.                                                                   |
| 1    | Schema errors, warnings under `--strict`, or generated output out of date. |
| 2    | Usage error or invalid `restc.yaml`.                                       |
| 3    | A plugin failed.                                                           |

## Generating code

Run one build from the command line. This example uses the reference `echo` plugin:

```sh
restc build server --dir hello --out gen --plugin echo
```

Or describe your builds in a `restc.yaml` at the project root and run them all:

```sh
restc build
restc build --check --strict   # CI: fail on drift or warnings
```

```yaml
version: 1
builds:
  - name: api
    role: server
    dir: hello
    out: gen
    plugins:
      - id: echo
        options:
          host-env: RESTC_GREETER_API_HOST
```

Build parameters come from `restc.yaml` or from the command line, never both. A schema for the file is in [`restc.schema.json`](restc.schema.json).

The output directory belongs to restc: generated files are created, replaced and removed to match the plugin output, so never edit them by hand. Commit them if you want `--check` to guard them in CI.

## Writing a plugin

A plugin is an executable named `restc-gen-<id>`. It implements two commands:

- `handshake` prints a manifest: the plugin name and version, the model versions it supports, the roles it generates and its typed options.
- `generate client|server` reads one JSON request on stdin (the checked model and the options) and writes a JSON response with the files to create and any diagnostics.

Plugin output must be deterministic. Go plugins can use the public [`plugin`](plugin) package, which provides the protocol types and a `Serve` entry point. [`cmd/restc-gen-echo`](cmd/restc-gen-echo) is a minimal working example.

## Repository layout

```
cmd/restc            the compiler CLI
cmd/restc-gen-echo   reference plugin
model/               the checked model, public
plugin/              the plugin SDK, public
internal/            lexer, parser, checker and the CLI machinery
api/                 the example Greeter API
```

## License

restc is free software, licensed under the [GNU General Public License v3.0 or later](LICENSE).
