# Tutorial: Getting started with multi-module workspaces

Source: <https://go.dev/doc/tutorial/workspaces> · Persian: [Summary.fa.md](Summary.fa.md) · Index: [../README.md](../README.md)

## What you will learn

- What a workspace is: several modules on your disk, built together as if they were one.
- How `go work init` and `go work use` write the `go.work` file.
- How a local copy of a dependency replaces the downloaded one, without touching any `go.mod`.
- How to check what the build looks like without the workspace (`GOWORK=off`).
- What is left to do before the change can ship: tag a release, then raise the requirement.

## Prerequisites

- Go installed. The page asks for a recent version; workspaces exist since Go 1.18. Everything below was run with `go1.27.4` on Linux.
- `git`, to clone the dependency's source.
- A text editor and a terminal.
- Earlier steps: [getting-started](../getting-started/Summary.md) for `go mod init` and `go get`, [create-module](../create-module/Summary.md) for library modules.

## Big picture

You write a program that uses a library from the internet. Then you want to add a function to that library and use it right away, before it is released. A workspace lets the program build against your local clone.

```mermaid
flowchart LR
    A[Create module hello] --> B[go get the reverse package]
    B --> C[go work init ./hello]
    C --> D[git clone the library]
    D --> E[go work use ./example/hello]
    E --> F[Add reverse.Int locally]
    F --> G[go run ./hello uses the local code]
    G --> H[Later: tag a release and go get it]
```

## Step by step

### 1. Create the workspace folder

The workspace is only a folder that will hold the modules side by side. It is not a module itself.

```bash
mkdir workspace
cd workspace
```

### 2. Create the `hello` module

This is the program. It gets its own folder and its own `go.mod`.

```bash
mkdir hello
cd hello
go mod init example.com/hello
```

```text
go: creating new go.mod: module example.com/hello
```

### 3. Add the dependency

`go get` downloads the library into the module cache and records the version in `go.mod`.

```bash
go get golang.org/x/example/hello/reverse
```

```text
go: added golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
```

The version string will differ on your machine: the library has no tagged release, so Go builds a version from the latest commit.

### 4. Write and run the program

Create `hello/hello.go`:

```go
package main

import (
	"fmt"

	"golang.org/x/example/hello/reverse"
)

func main() {
	fmt.Println(reverse.String("Hello"))
}
```

```bash
go run .
```

```text
olleH
```

### 5. Create the workspace file

Go back up to `workspace/`. From here the `go` command finds no `go.mod`, so it does not know what to build:

```bash
cd ..
go run ./hello
```

```text
go: go.mod file not found in current directory or any parent directory; see 'go help modules'
```

`go work init` creates `go.work` and lists `hello` in it. After that, every `go` command run in this folder or below treats the listed modules as the modules being built.

```bash
go work init ./hello
```

`go.work`:

```text
go 1.27.4

use ./hello
```

- `go 1.27.4`: the Go version this file is written for.
- `use ./hello`: the module in that folder is a main module of the workspace.

```bash
go run ./hello
```

```text
olleH
```

### 6. Clone the library next to the program

To change the library you need its source in a folder you can edit. The module cache is read-only.

```bash
git clone https://go.googlesource.com/example
```

The clone is not part of the workspace yet. The program still builds against the downloaded copy:

```bash
go list -m all
```

```text
example.com/hello
golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
```

### 7. Add the clone to the workspace

`go work use` adds a second `use` line. From now on, any import of `golang.org/x/example/hello/...` resolves to the clone instead of the module cache.

```bash
go work use ./example/hello
```

`go.work`:

```text
go 1.27.4

use (
	./example/hello
	./hello
)
```

Check where the module comes from now: the version is empty and the directory is your clone.

```bash
go list -m -f '{{.Path}} {{.Version}} {{.Dir}}' golang.org/x/example/hello
```

```text
golang.org/x/example/hello  /tmp/tmp.0D0sCqfFeJ/workspace/example/hello
```

### 8. Add a function to the library

Create `example/hello/reverse/int.go`. It reuses the existing `String` function: number to text, reverse, text back to number.

```go
package reverse

import "strconv"

// Int returns the decimal reversal of the integer i.
func Int(i int) int {
	i, _ = strconv.Atoi(String(strconv.Itoa(i)))
	return i
}
```

### 9. Use the new function in the program

Replace `hello/hello.go`:

```go
package main

import (
	"fmt"

	"golang.org/x/example/hello/reverse"
)

func main() {
	fmt.Println(reverse.String("Hello"), reverse.Int(24601))
}
```

```bash
go run ./hello
```

```text
olleH 10642
```

`reverse.Int` exists only in your clone, and the program already uses it. `hello/go.mod` was not edited.

### 10. Later: release, then require

The workspace is a development tool. Other people and CI do not have your clone, so the change has to be published. The page describes this step but does not run it:

1. Commit and push the library change, then tag a release (the page uses `v0.1.0` as an example).
2. In `hello`, require that release.

```bash
cd hello
go get golang.org/x/example/hello@v0.1.0
```

That tag is hypothetical; today the command answers:

```text
go: golang.org/x/example/hello@v0.1.0: invalid version: unknown revision hello/v0.1.0
```

## Key concepts

| Concept | Meaning |
| --- | --- |
| Workspace | A set of local modules that the `go` command builds together. |
| `go.work` | The file that lists those modules. Found by walking up from the current folder. |
| `use` directive | Adds one module folder to the workspace as a main module. |
| Main module | A module whose code you are building, as opposed to a downloaded dependency. |
| Module cache | Read-only folder (`~/go/pkg/mod`) holding downloaded dependencies. |
| `GOWORK` | Environment variable: path of the active `go.work`; `off` disables workspace mode. |
| `go.work.sum` | Checksums for workspace dependencies that are in no module's `go.sum`. |
| `replace` directive | The older way to point a dependency at a local folder; lives in `go.mod` or `go.work`. |

## More examples

### See what CI will see

`GOWORK=off` turns the workspace off for one command. The program is then built against the downloaded version, which has no `Int` yet. Run from `hello/`:

```bash
GOWORK=off go run .
```

```text
# example.com/hello
./hello.go:10:47: undefined: reverse.Int
```

Takeaway: a green build inside a workspace says nothing about the build without it. Run with `GOWORK=off` before you push.

### Add every module under a folder

The cloned repository holds several modules. `-r` walks the folder tree and adds each folder that has a `go.mod`. It also drops entries whose folder is gone.

```bash
go work use -r .
```

`go.work`:

```text
go 1.27.4

use (
	./example
	./example/hello
	./example/helloserver
	./example/outyet
	./example/ragserver/ragserver
	./example/ragserver/ragserver-genkit
	./example/ragserver/ragserver-langchaingo
	./hello
)
```

Takeaway: `go work use -r .` is the quick way to build `go.work` for a multi-module repository, but it adds everything, wanted or not.

### Read and edit `go.work` from a script

`go work edit` changes the file without an editor. `-json` prints it in a form a script can read.

```bash
go work edit -json
```

```text
{
	"Go": "1.27.4",
	"Use": [
		{
			"DiskPath": "./example/hello"
		},
		{
			"DiskPath": "./hello"
		}
	]
}
```

The same redirect can be written as a `replace` instead of a `use`:

```bash
go work edit -dropuse ./example/hello -replace golang.org/x/example/hello=./example/hello
go run ./hello
```

```text
go 1.27.4

use ./hello

replace golang.org/x/example/hello => ./example/hello
```

```text
olleH 10642
```

Takeaway: `use` makes a folder a module you build and test; `replace` only redirects a dependency. Prefer `use` for code you are editing.

## How it works

One import, two possible sources. The `go.work` file decides which one wins:

```mermaid
sequenceDiagram
    participant U as You
    participant G as go command
    participant W as go.work
    participant L as Local clone
    participant C as Module cache
    U->>G: go run ./hello
    G->>W: walk up folders, find go.work
    W-->>G: use ./hello and ./example/hello
    G->>G: hello imports golang.org/x/example/hello/reverse
    alt module is listed in go.work
        G->>L: read example/hello/reverse
    else GOWORK=off or not listed
        G->>C: read the version pinned in hello/go.mod
    end
    G-->>U: olleH 10642
```

## Common mistakes

| Mistake or error message | Cause | Fix |
| --- | --- | --- |
| `go: go.mod file not found in current directory or any parent directory; see 'go help modules'` | `go run ./hello` in the workspace folder before `go.work` exists (or with `GOWORK=off`). `go mod tidy` there gives the same message, because it works on one module only. | Run `go work init ./hello`; run `go mod tidy` inside the module folder. |
| `go: .../workspace/go.work already exists` | `go work init` run a second time. | Add modules with `go work use <dir>`. |
| `directory example/hello is contained in a module that is not one of the workspace modules listed in go.work. You can add the module to the workspace using: go work use example/hello` | Building a module that sits under the workspace folder but is not listed. | Run the suggested `go work use` command. |
| `pattern ./...: directory prefix . does not contain modules listed in go.work or their selected dependencies` | `go build ./...` in the workspace root. The root is not inside any module. | Name the modules: `go build ./hello/... ./example/hello/...`. |
| `undefined: reverse.Int` | Built without the workspace, so the downloaded version is used. | Build inside the workspace while developing; release the library and `go get` it for everyone else. |
| `go: cannot load module example/hello listed in go.work file: open example/hello/go.mod: no such file or directory` | A folder listed in `go.work` was moved or deleted. | Fix the path, or run `go work use -r .` to drop stale entries. |
| `go: directory missing does not exist` | `go work use` on a folder that is not there. | Check the path; it is relative to where you run the command. |
| `go: module hello listed in go.work file requires go >= 1.27.4, but go.work lists go 1.10; to download and use go 1.27.4: go work use` | The `go` line in `go.work` is older than a module's `go` line. | Run `go work use` with no arguments; it raises the version line. |
| `go: golang.org/x/example/hello@v0.1.0: invalid version: unknown revision hello/v0.1.0` | `go get` of a tag that was never pushed. | Tag and push the release first. Note the tag name for a module in a subfolder: `hello/v0.1.0`. |

## In real backend work

- The usual case: a service and a shared library (auth client, logging, generated API types) live in separate modules, and one feature needs changes in both. A workspace lets you write and test both sides before anything is tagged.
- Before workspaces this was done with `replace` in the service's `go.mod`, and sooner or later a `replace => ../mylib` got committed and broke CI. `go.work` keeps the local override out of `go.mod`.
- Treat `go.work` as personal, like an editor setting: most teams put `go.work` and `go.work.sum` in `.gitignore`. A committed `go.work` changes builds for everyone who clones the repository. A multi-module monorepo where all modules are always built together is the common exception.
- CI and Docker builds should be able to run with `GOWORK=off`. That proves each `go.mod` is complete on its own and that no code depends on an unreleased change.
- `go work sync` writes the workspace's dependency versions back into the modules' `go.mod` files. On the eight-module workspace above it edited `go.mod` and `go.sum` in four modules, so read `git diff` after it.
- Order of a cross-module change: merge and tag the library, `go get` the new tag in the service, then merge the service. The workspace only shortens the loop before that.

## Recap

- A workspace is a `go.work` file listing local modules; the `go` command finds it by walking up from the current folder.
- `go work init <dir>` creates it, `go work use <dir>` adds a module, `go work use -r .` adds all of them.
- A module listed with `use` overrides the downloaded copy of the same module path; `go.mod` stays as it is.
- `GOWORK=off` shows the build other people get.
- Shipping still needs a tagged release and a `go get` of that tag.

The page names no next tutorial. Reference for everything else: <https://go.dev/ref/mod#workspaces>

Previous: [Create a Go module](../create-module/Summary.md)
