# tutorial

Practice files for the official Go tutorials: <https://go.dev/doc/tutorial/>

One directory per tutorial, each with its own `go.mod`, exactly as the tutorial instructs:

```
tutorial/<tutorial-slug>/go.mod
tutorial/<tutorial-slug>/*.go
```

Example, for "Getting started":

```bash
mkdir tutorial/hello && cd tutorial/hello
go mod init example/hello
go run .
```
