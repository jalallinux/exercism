# Repository Guide

## Purpose

This repository is a place for practicing and learning the Go programming language. Concept experiments live in `concepts`, official tutorial work in `tutorial`, and Exercism solutions in `solutions`.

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

## The `tutorial` directory

The `tutorial` directory follows the [official Go tutorials](https://go.dev/doc/tutorial/). Each page of the tutorial is one step folder, named after the last segment of the page URL:

```
tutorial/README.md                      index of all steps
tutorial/<slug>/Summary.md              English summary of the page
tutorial/<slug>/Summary.fa.md           Persian summary of the page
tutorial/<slug>/go.mod, *.go            practice code, written by hand
```

- Add or refresh a step only through the `go-tutorial` skill (`.claude/skills/go-tutorial/SKILL.md`), one page per run.
- Every step folder has both summaries and exactly one row in the `tutorial/README.md` index.
- The practice code is the owner's own work; do not write or change it unless asked.

## The `concepts` directory

The `concepts` directory holds small runnable experiments, one directory per Go concept. Every concept is a `package main` inside the single `concepts` module (`concepts/go.mod`), run from inside `concepts` with `go run ./<concept>`:

```
concepts/go.mod
concepts/<concept>/<concept>.go
```

Example: `concepts/maps/maps.go`.

## Rules

- The repository root holds no Go files (`go.mod`, `*.go`); keep it that way.

- Unless the work is directly about an Exercism exercise, make no changes inside `solutions`: no creating, editing, moving, or deleting.
- Scratch code, notes, tools, and anything that is not an Exercism exercise go outside `solutions`: concept experiments in `concepts`, tutorial work in `tutorial`.
- Files in `solutions` are synced from Exercism through `[Sync Iteration] <track>/<exercise>/<iteration>` commits; do not bulk-format or rewrite them.
