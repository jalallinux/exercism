# Tutorial: Get started with Go

Source: <https://go.dev/doc/tutorial/getting-started> · Persian: [Summary.fa.md](Summary.fa.md) · Index: [../README.md](../README.md)

## What you will learn

- How to create a Go module with `go mod init`.
- How to write and run the smallest Go program.
- How to use a package written by someone else.
- What `go.mod` and `go.sum` are, and who writes them.

## Prerequisites

- Go installed (`go version` prints a version). Everything below was run with `go1.27.4` on Linux.
- A text editor and a terminal.
- No earlier step is needed; this is the first one.

## Big picture

```mermaid
flowchart LR
    A[Create a folder] --> B[go mod init]
    B --> C[Write hello.go]
    C --> D[go run .]
    D --> E[Import rsc.io/quote]
    E --> F[go mod tidy]
    F --> G[go run .]
```

## Step by step

### 1. Create a folder and a module

Go code lives in a *module*: a folder with a `go.mod` file that gives the code a name and lists its dependencies. Without it, the `go` command refuses to run anything.

In this repository the folder is `tutorial/getting-started/`:

```bash
cd tutorial/getting-started
go mod init example/hello
```

```text
go: creating new go.mod: module example/hello
```

The new `go.mod` has two lines: the module path and the Go version.

```text
module example/hello

go 1.27.4
```

`example/hello` is a placeholder path. It is fine for code that nobody else will import.

### 2. Write the program

Create `hello.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

Three things make this a program:

- `package main` marks the folder as an executable, not a library.
- `import "fmt"` brings in the standard library package for formatted text.
- `func main()` is where the program starts.

### 3. Run it

`go run .` compiles the package in the current folder and runs it, without leaving a binary behind.

```bash
go run .
```

```text
Hello, World!
```

### 4. Use an external package

Packages outside the standard library are found on <https://pkg.go.dev>. The tutorial uses `rsc.io/quote`, a tiny package that returns famous sayings.

Change `hello.go` to:

```go
package main

import "fmt"

import "rsc.io/quote"

func main() {
	fmt.Println(quote.Go())
}
```

Running it now fails, because `go.mod` does not list the new dependency yet:

```text
hello.go:5:8: no required module provides package rsc.io/quote; to add it:
	go get rsc.io/quote
```

### 5. Let Go resolve the dependency

`go mod tidy` reads the imports in your code, downloads what is missing, and rewrites `go.mod` to match.

```bash
go mod tidy
```

```text
go: finding module for package rsc.io/quote
go: downloading rsc.io/quote v1.5.2
go: found rsc.io/quote in rsc.io/quote v1.5.2
go: downloading rsc.io/sampler v1.3.0
go: downloading golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
```

`go.mod` now records the exact versions, and a new `go.sum` file holds their checksums:

```text
module example/hello

go 1.27.4

require rsc.io/quote v1.5.2

require (
	golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c // indirect
	rsc.io/sampler v1.3.0 // indirect
)
```

`// indirect` means: your code does not import it, but one of your dependencies does.

### 6. Run it again

```bash
go run .
```

```text
Don't communicate by sharing memory, share memory by communicating.
```

## Key concepts

| Concept | Meaning |
| --- | --- |
| Module | A folder tree with one `go.mod`; the unit that gets a version and is downloaded. |
| Module path | The module's name (`example/hello`); the prefix of every import path inside it. |
| Package | One folder of `.go` files that share a `package` name. |
| `package main` | A package that builds into an executable and must have `func main()`. |
| `go.mod` | Module path, Go version, and required dependency versions. |
| `go.sum` | Checksums of every downloaded module, so a download cannot change silently. |
| `go run .` | Compile and run the package in the current folder. |
| `go mod tidy` | Make `go.mod` and `go.sum` match the imports in the code: add missing, drop unused. |

## More examples

### One import block, several functions

The idiomatic form groups imports in one block: standard library first, a blank line, then third-party packages.

```go
package main

import (
	"fmt"

	"rsc.io/quote"
)

func main() {
	fmt.Println(quote.Hello())
	fmt.Println(quote.Glass())
	fmt.Println(quote.Opt())
}
```

```text
Hello, world.
I can eat glass and it doesn't hurt me.
If a program is too slow, it must have a loop.
```

Takeaway: an exported name starts with a capital letter, which is why `quote.Go` and `fmt.Println` are callable from outside their package.

### Build a real binary

`go run` throws the binary away. `go build` keeps it, named after the last part of the module path.

```bash
go build
./hello
```

```text
Hello, world.
I can eat glass and it doesn't hurt me.
If a program is too slow, it must have a loop.
```

Takeaway: `go run` is for development, `go build` is what you ship.

### Read a command-line argument

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	name := "World"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Printf("Hello, %s!\n", name)
}
```

```bash
go run .
go run . Gopher
```

```text
Hello, World!
Hello, Gopher!
```

Takeaway: `os.Args[0]` is the program itself, real arguments start at index 1. This version no longer imports `rsc.io/quote`, so running `go mod tidy` again removes the `require` lines from `go.mod`.

## How it works

What happens when you run `go mod tidy`, then `go run .`:

```mermaid
sequenceDiagram
    participant You
    participant Go as go command
    participant Proxy as proxy.golang.org
    participant Cache as Module cache
    You->>Go: go mod tidy
    Go->>Go: Read imports in *.go
    Go->>Proxy: Which version of rsc.io/quote?
    Proxy-->>Go: v1.5.2 and its own dependencies
    Go->>Cache: Store downloaded modules
    Go->>Go: Write go.mod and go.sum
    You->>Go: go run .
    Go->>Cache: Load rsc.io/quote v1.5.2
    Go-->>You: Compile, run, print output
```

The resulting dependency graph, as printed by `go list -m all`:

```mermaid
flowchart TD
    A[example/hello] --> B[rsc.io/quote v1.5.2]
    B --> C[rsc.io/sampler v1.3.0]
    C --> D[golang.org/x/text]
```

## Common mistakes

| Error message | Cause | Fix |
| --- | --- | --- |
| `go: go.mod file not found in current directory or any parent directory` | You ran `go run .` outside a module. | Run `go mod init <path>` first, or `cd` into the module. |
| `no required module provides package rsc.io/quote` | The import is in the code but not in `go.mod`. | Run `go mod tidy`. |
| `"os" imported and not used` | An import that nothing uses is a compile error in Go, not a warning. | Remove the import, or use it. |
| `package example/hello is not a main package` | The file starts with another package name, such as `package hello`. | Use `package main`. |
| `function main is undeclared in the main package` | `main` is missing or misspelled, such as `func Main()`. | Declare `func main()`, lowercase. |

## In real backend work

- Name the module after its repository (`github.com/acme/billing`), not `example/...`. The module path is how other code imports yours.
- Commit both `go.mod` and `go.sum`. They are what makes a build on CI identical to the one on your machine.
- Run `go mod tidy` in CI and fail the build if it changes a file. That catches forgotten or unused dependencies early.
- A service is shipped as the output of `go build`: one self-contained binary, which is why Go container images can be very small.
- Every dependency, direct or `// indirect`, is code you run in production. Keep the list short and check it with `govulncheck`.

## Recap

- A module is a folder with `go.mod`; create it with `go mod init`.
- An executable is `package main` plus `func main()`.
- `go run .` compiles and runs; `go build` leaves a binary.
- `go mod tidy` keeps `go.mod` and `go.sum` in sync with your imports.

Next: [Create a Go module](https://go.dev/doc/tutorial/create-module)
