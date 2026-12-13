# Introduction to Algorithms — Go

A collection of Go projects and exercises covering command-line tools, ASCII art, classic algorithms, graph simulation, web applications, and containerization. Each project lives in its own directory and is an **independent Go module**, so it can be built, run, and tested on its own.

---

## Table of Contents

- [Projects](#projects)
- [Repository Layout](#repository-layout)
- [Prerequisites](#prerequisites)
- [Running a Project](#running-a-project)
- [Testing](#testing)
- [Continuous Integration](#continuous-integration)
- [Advent of Code](#advent-of-code)
- [Notes](#notes)
- [Author](#author)

---

## Projects

| # | Directory | Description | Type |
|---|---|---|---|
| 1 | [`1.go-reloaded`](./1.go-reloaded) | Text processor that applies `(up)`, `(low)`, `(cap)`, `(hex)`, `(bin)` markers, fixes articles, punctuation, and quotes. | CLI |
| 2 | [`2.ascii-art`](./2.ascii-art) | Converts text into ASCII art using `standard`, `shadow`, or `thinkertoy` banners. | CLI |
| 3 | [`3.ascii-art-web`](./3.ascii-art-web) | Browser front end for the ASCII art generator with form handling and error pages. | Web |
| 4 | [`4.Dockerize`](./4.Dockerize) | Multi-stage Docker build of the ASCII art web app with a minimal runtime image. | Docker / Web |
| 4.1 | [`4.1.Tetris-Optimizer`](./4.1.Tetris-Optimizer) | Parses and validates tetromino files as a step toward optimal board packing. | CLI |
| 5 | [`5.push-swap`](./5.push-swap) | Sorts two stacks using a limited instruction set; includes a `checker` for validating instruction sequences. | CLI |
| 6 | [`6.groupie-tracker`](./6.groupie-tracker) | Web app consuming the Groupie Trackers API with live search, filtering, and artist pages. | Web |
| 7 | [`7.lem-in`](./7.lem-in) | Ant-farm simulation: parses a colony map, finds vertex-disjoint paths, and simulates the fastest flow of ants. | CLI |
| 8 | [`8.forum`](./8.forum) | Server-rendered forum with SQLite, templates, authentication scaffolding, posts, comments, and reactions. | Web |
| — | [`Group`](./Group) | Team forum project: full implementation with sessions, bcrypt passwords, posts, comments, reactions, filters, and Docker. | Web / Docker |
| — | [`Advent-of-code-challenges`](./Advent-of-code-challenges) | Solutions for Advent of Code 2024 and 2026. | CLI |

Deeper documentation is available in the per-project READMEs:

- [`1.go-reloaded/README.md`](./1.go-reloaded/README.md)
- [`3.ascii-art-web/README.md`](./3.ascii-art-web/README.md)
- [`4.Dockerize/README.md`](./4.Dockerize/README.md)
- [`5.push-swap/PROJECT.Rmd`](./5.push-swap/PROJECT.Rmd)
- [`6.groupie-tracker/README.md`](./6.groupie-tracker/README.md)
- [`7.lem-in/README.md`](./7.lem-in/README.md)
- [`Group/README.md`](./Group/README.md)
- [`8.forum/Project.Rmd`](./8.forum/Project.Rmd)

---

## Repository Layout

```text
Introduction-to-Algorithms-Go/
├── 1.go-reloaded/              # text processing CLI
├── 2.ascii-art/                # ASCII art CLI
├── 3.ascii-art-web/            # ASCII art web app
├── 4.Dockerize/                # Dockerized ASCII art web app
├── 4.1.Tetris-Optimizer/       # tetromino parser and validator
├── 5.push-swap/                # two-stack sorting + checker
├── 6.groupie-tracker/          # artist tracker web app
├── 7.lem-in/                   # ant colony pathfinding simulation
├── 8.forum/                    # server-rendered forum
├── Group/                      # team forum implementation
├── Advent-of-code-challenges/  # 2024 and 2026 solutions
└── .github/workflows/ci.yml    # runs tests across every module
```

Every directory with a `go.mod` is a separate module — there is no workspace or root `go.mod`.

---

## Prerequisites

- **Go 1.24.5 or newer** (the forum modules target Go 1.25).
- **Docker** — only needed for `4.Dockerize` and `Group`.
- **Internet connection** — only needed for `6.groupie-tracker`, which calls an external API.

Check your Go version:

```bash
go version
```

---

## Running a Project

Because each project is its own module, `cd` into its directory first.

### 1. go-reloaded

```bash
cd 1.go-reloaded
go run ./cmd/text-processor input.txt output.txt
```

The processed text is written to `output.txt` and printed to the terminal.

### 2. ascii-art

```bash
cd 2.ascii-art
go run . "Hello" standard
```

The banner argument is optional and defaults to `standard`. Use `\n` inside the input string for multi-line output.

### 3. ascii-art-web

```bash
cd 3.ascii-art-web
go run .
```

Open <http://localhost:8080>.

### 4. Dockerize

```bash
cd 4.Dockerize
docker image build -t ascii-art-web:1.0 .
docker run -p 8080:8080 --detach --name ascii-art-container ascii-art-web:1.0
```

Open <http://localhost:8080>. See the [project README](./4.Dockerize/README.md) for image-size and metadata verification commands.

### 4.1 Tetris-Optimizer

```bash
cd 4.1.Tetris-Optimizer
go run ./cmd testdata/sample.txt
```

The parser validates tetromino files and prints the pieces it finds.

### 5. push-swap

```bash
cd 5.push-swap

# Generate sorting instructions
go run ./cmd/push-swap "3 1 2"

# Validate an instruction sequence (reads instructions from stdin)
go run ./cmd/push-swap "3 1 2" | go run ./cmd/checker "3 1 2"
```

Small stacks (2–5 numbers) use hand-written optimal cases; larger stacks use a greedy chunk-based strategy.

### 6. groupie-tracker

```bash
cd 6.groupie-tracker
go run ./cmd/server
```

Open <http://localhost:8080>. Search and filtering happen live through `/api/search` and `/api/filter`.

### 7. lem-in

```bash
cd 7.lem-in
go run ./cmd/lem-in testdata/example00.txt
```

The program prints the colony map followed by the turn-by-turn movement of every ant.

### 8. forum

```bash
cd 8.forum
go run ./cmd/server
```

Open <http://localhost:8080>. The database defaults to `./forum.db`; override it with `FORUM_DB_PATH`.

### Group forum

```bash
cd Group
go run ./cmd/server
```

Or build the container:

```bash
cd Group
docker build -t forum .
docker run -p 8080:8080 forum
```

A small utility for inspecting the SQLite database is also included:

```bash
go run viewdb.go forum.db
```

---

## Testing

Run the tests for a single module:

```bash
cd 7.lem-in
go test ./...
```

Modules with unit tests include `1.go-reloaded`, `2.ascii-art`, `3.ascii-art-web`, `4.Dockerize`, `6.groupie-tracker`, `7.lem-in`, `8.forum`, and `Group`.

To test every module in one pass from the repository root:

```bash
# PowerShell
Get-ChildItem -Recurse -Filter go.mod | ForEach-Object { Push-Location $_.DirectoryName; go test ./...; Pop-Location }

# Bash
find . -name go.mod -execdir go test ./... \;
```

---

## Continuous Integration

The GitHub Actions workflow in [`.github/workflows/ci.yml`](./.github/workflows/ci.yml) runs on every push and pull request:

1. Checks out the repository.
2. Installs Go 1.25.0.
3. Finds every `go.mod` and runs `go test ./...` in each module.

---

## Advent of Code

Solutions live under `Advent-of-code-challenges/`:

```text
Advent-of-code-challenges/
├── 2024/
│   ├── Day1/part1, Day1/part2
│   └── Day2/part1
└── 2026/
    ├── Day1/
    └── Day2/
```

Each day is a standalone `package main`. Some solutions read from an `input.txt` in the working directory:

```bash
cd Advent-of-code-challenges/2026/Day1
go run .
```

---

## Notes

- Each project is intentionally self-contained; dependencies and Go versions are declared per module.
- Most projects use only the Go standard library.
- `8.forum` uses the pure-Go `modernc.org/sqlite` driver, so it builds without CGO.
- `Group` uses `mattn/go-sqlite3` (CGO) plus `golang.org/x/crypto` for bcrypt, which is why its Docker image uses a Debian runtime with `libsqlite3-0`.
- `4.1.Tetris-Optimizer` currently focuses on parsing and validation; full board packing is still in progress.

---

## Author

**Eddy Odero**

- GitHub: [Eddy-Odero](https://github.com/Eddy-Odero)
