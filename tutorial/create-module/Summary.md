# Tutorial: Create a Go module

Source: <https://go.dev/doc/tutorial/create-module> · Persian: [Summary.fa.md](Summary.fa.md) · Index: [../README.md](../README.md)

## What you will learn

- How a library module differs from a program: no `package main`, no `func main()`.
- How to start a module with a real-looking module path.
- How to write a function other packages can call (an exported name).
- What `:=` and `fmt.Sprintf` do.
- How to check a library that you cannot run.

## Prerequisites

- Go installed. Everything below was run with `go1.27.4` on Linux.
- A text editor and a terminal.
- Earlier step: [getting-started](../getting-started/Summary.md), for `go mod init` and `go run`.

## Big picture

This page is part one of seven. It builds only the library; the caller comes on the next page.

```mermaid
flowchart LR
    A[Create greetings folder] --> B[go mod init example.com/greetings]
    B --> C[Write greetings.go]
    C --> D[package greetings]
    D --> E[Exported func Hello]
    E --> F[go build and go vet]
    F --> G[Next page: call it from another module]
```

## Step by step

### 1. Create the folder

A module is a folder, so the library gets its own. In this repository that folder is `tutorial/create-module/`; the tutorial itself calls it `greetings`.

```bash
mkdir greetings
cd greetings
```

### 2. Start the module

`go mod init` writes `go.mod`. The argument is the module path: the name other code will put in its `import` line. For a published module it must be the address Go tools can download it from, which in practice is the repository URL.

```bash
go mod init example.com/greetings
```

```text
go: creating new go.mod: module example.com/greetings
```

The file holds the module path and the Go version, nothing else yet:

```text
module example.com/greetings

go 1.27.4
```

Dependencies are added to this file later, with exact versions. That is what makes a build repeatable.

### 3. Write the library code

Create `greetings.go`:

```go
package greetings

import "fmt"

// Hello returns a greeting for the named person.
func Hello(name string) string {
	// Return a greeting that embeds the name in a message.
	message := fmt.Sprintf("Hi, %v. Welcome!", name)
	return message
}
```

Line by line:

- `package greetings` names the package. It is not `main`, so this folder is a library.
- `func Hello(name string) string` takes one `string` and returns one `string`. The type comes after the name.
- `Hello` starts with a capital letter, so it is *exported*: code in other packages may call it.
- `message := ...` declares a variable and gives it a value in one go. Go works out the type from the right-hand side.
- `fmt.Sprintf` builds a string from a format and values. `%v` means "the value, in its default form". Unlike `Println`, it prints nothing; it returns the text.

The long form of the `:=` line is:

```go
var message string
message = fmt.Sprintf("Hi, %v. Welcome!", name)
```

### 4. Check it without running it

A library has no `main`, so `go run .` refuses it:

```text
package example.com/greetings is not a main package
```

Use `go build` and `go vet` instead. On a library, `go build` only checks that the code compiles and writes no file; `go vet` looks for suspicious code. Both print nothing when all is well.

```bash
go build
go vet ./...
```

The real run comes on the next page, where a second module calls `Hello`.

## Key concepts

| Concept | Meaning |
| --- | --- |
| Library package | Any package not named `main`; it is imported, never run. |
| Module path | The module's name and download address (`example.com/greetings`). |
| Exported name | A name starting with a capital letter; visible outside its package. |
| Unexported name | A name starting with a lowercase letter; private to its package. |
| `:=` | Short variable declaration: declare and assign, type inferred. Only inside functions. |
| `fmt.Sprintf` | Formats values into a string and returns it. |
| `%v` | Format verb for a value's default form. |
| Doc comment | A comment right above a declaration, starting with its name; shown by `go doc`. |

## More examples

### Read your own documentation

The comment above `Hello` is not decoration. Go tooling turns it into documentation.

```bash
go doc Hello
```

```text
package greetings // import "example.com/greetings"

func Hello(name string) string
    Hello returns a greeting for the named person.
```

Takeaway: a comment that starts with the function's name is the function's documentation, on your machine and on pkg.go.dev.

### A private helper and a caller in the same module

One module can hold several packages. Here `Hello` uses an unexported helper, and a `main` package under `cmd/hello` calls `Hello`.

`greetings.go`:

```go
package greetings

import "fmt"

// Hello returns a greeting for the named person.
func Hello(name string) string {
	return format("Hi", name)
}

// format is unexported: only code inside package greetings can call it.
func format(prefix, name string) string {
	return fmt.Sprintf("%v, %v. Welcome!", prefix, name)
}
```

`cmd/hello/main.go`:

```go
package main

import (
	"fmt"

	"example.com/greetings"
)

func main() {
	fmt.Println(greetings.Hello("Gladys"))
}
```

```bash
go run ./cmd/hello
go list ./...
```

```text
Hi, Gladys. Welcome!
example.com/greetings
example.com/greetings/cmd/hello
```

Calling `greetings.format("Hi", "Gladys")` from `main` does not compile:

```text
cmd/hello/main.go:10:24: name format not exported by package greetings
```

Takeaway: the import path of a package is the module path plus its folder, and a lowercase name is the only "private" keyword Go has.

### Three verbs, one value

```go
package greetings

import "fmt"

// Describe shows how three format verbs print the same value.
func Describe(name string) string {
	return fmt.Sprintf("%v | %q | %T", name, name, name)
}
```

Called with `"Gladys"` from the same `cmd/hello` program:

```text
Gladys | "Gladys" | string
```

Takeaway: `%v` is the default form, `%q` adds quotes (handy in logs, where an empty string would be invisible), `%T` prints the type.

## How it works

Packages live inside a module, and the first letter of a name decides who can see it:

```mermaid
flowchart TD
    subgraph M[Module example.com/greetings]
        GM[go.mod]
        subgraph P1[package greetings]
            H[Hello - exported]
            F[format - unexported]
            H --> F
        end
        subgraph P2[package main in cmd/hello]
            MAIN[main]
        end
    end
    MAIN -->|allowed| H
    MAIN -.->|compile error| F
```

## Common mistakes

| Mistake or error message | Cause | Fix |
| --- | --- | --- |
| `package example.com/greetings is not a main package` | `go run .` on a library. | Check it with `go build` and `go vet`; run it through a `main` package. |
| `go: cannot determine module path for source directory ... (outside GOPATH, module path must be specified)` | `go mod init` with no argument. | Give the path: `go mod init example.com/greetings`. |
| `go: .../greetings/go.mod already exists` | `go mod init` run a second time. | Nothing to do; edit `go.mod` if the path is wrong. |
| `name format not exported by package greetings` | Another package calls a lowercase name. | Rename it with a capital letter, or call an exported function. |
| `syntax error: non-declaration statement outside function body` | `:=` used at package level. | Use `var message = "Hi"` outside functions. |
| `declared and not used: message` | A local variable that is never read. | Use it or delete it. |
| `no new variables on left side of :=` | `:=` on a variable that already exists. | Use `=` to assign. |
| `missing return` | The function promises a `string` but does not return one. | Add `return message`. |
| `found packages greetings (greetings.go) and hello (other.go)` | Two `package` names in one folder. | One folder, one package name. |
| `fmt.Sprintf format %d has arg name of wrong type string` | Wrong verb for the value. `go build` passes; only `go vet` reports it. | Use `%v` or `%s`, and run `go vet`. |

## In real backend work

- The module path is a public contract. Use the repository address (`github.com/acme/greetings`); renaming it later breaks every importer.
- Exported names are your API. Start with everything unexported and capitalize only what callers need: adding to an API is easy, removing from it is a breaking change.
- Return values instead of printing. `Hello` returns a string and leaves the output to the caller, so it can be tested and reused in an HTTP handler, a CLI or a queue worker.
- The usual service layout is one module with library packages plus thin `main` packages under `cmd/<name>`, exactly like the second example. Packages nobody outside should import go under `internal/`.
- Run `go vet ./...` in CI. The wrong-verb row above compiles cleanly and would ship a broken log line or message.
- Write the doc comment for every exported name. It is what editors, `go doc` and pkg.go.dev show to the next developer.

## Recap

- A library is a package with any name except `main`; it has no `func main()` and cannot be run directly.
- `go mod init <module path>` starts the module; the path is how others import it.
- Capital first letter means exported, lowercase means private to the package.
- `:=` declares and assigns inside a function; `fmt.Sprintf` returns formatted text.
- `go build` and `go vet` check a library; running it needs a caller.

Previous: [Get started with Go](../getting-started/Summary.md) · Next: [Getting started with multi-module workspaces](../workspaces/Summary.md)
