# Repository Guide

## Purpose

This repository is a place for practicing and learning the Go programming language. The repository root (`main.go` and `go.mod`) is a free scratch space for practice and experiments.

## The `solutions` directory

The `solutions` directory is only for [exercism.org](https://exercism.org) exercises. Nothing else belongs there.

Its structure is fixed and must stay exactly as it is:

```
solutions/<track>/<exercise-slug>/<iteration>/<exercise_name>.go
```

Example:

```
solutions/go/two-fer/1/two_fer.go
solutions/go/two-fer/2/two_fer.go
```

- `<track>`: the language track on Exercism (currently `go`).
- `<exercise-slug>`: the exercise name in kebab-case, as it appears on Exercism.
- `<iteration>`: the submission iteration number, starting at `1`. A new iteration gets a new directory; earlier iterations stay untouched.
- `<exercise_name>.go`: the file name in snake_case.

## Rules

- Unless the work is directly about an Exercism exercise, make no changes inside `solutions`: no creating, editing, moving, or deleting.
- Scratch code, notes, tools, and anything that is not an Exercism exercise go outside `solutions`, in the repository root.
- Files in `solutions` are synced from Exercism through `[Sync Iteration] <track>/<exercise>/<iteration>` commits; do not bulk-format or rewrite them.
