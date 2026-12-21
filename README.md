# exercism

A personal space for practicing and learning Go.

## Layout

- `solutions/` holds my [exercism.org](https://exercism.org) solutions, synced from Exercism:

  ```
  solutions/<track>/<exercise-slug>/<iteration>/<exercise_name>.go
  ```

- `tutorial/` holds my practice files for the [official Go tutorials](https://go.dev/doc/tutorial/), one directory (and one Go module) per tutorial. See [tutorial/README.md](tutorial/README.md).

- `concepts/` holds small runnable experiments, one directory per Go concept (`concepts/<concept>/<concept>.go`, `package main`). They share one module, `concepts/go.mod`.

The repository root holds no Go files.

## Running a concept

```bash
cd concepts && go run ./maps
```

## Rules

See [AGENTS.md](AGENTS.md) for the structure and rules of each directory.
