# exercism

A personal space for practicing and learning Go.

## Layout

- `solutions/` holds my [exercism.org](https://exercism.org) solutions, synced from Exercism:

  ```
  solutions/<track>/<exercise-slug>/<iteration>/<exercise_name>.go
  ```

- `tutorial/` holds my practice files for the [official Go tutorials](https://go.dev/doc/tutorial/): one folder per tutorial page, with an English and a Persian summary next to the practice code. Steps are added with the `go-tutorial` skill; the index is in [tutorial/README.md](tutorial/README.md).

- `concepts/` holds small runnable experiments, one directory per Go concept (`concepts/<concept>/<concept>.go`, `package main`). They share one module, `concepts/go.mod`.

The repository root holds no Go files.

## Running a concept

```bash
cd concepts && go run ./maps
```

## Rules

See [AGENTS.md](AGENTS.md) for the structure and rules of each directory.
