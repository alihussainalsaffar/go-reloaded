# go-reloaded

A command-line text-processing tool written in **Go** that reads a text file, applies a set of in-line transformation tags, and writes the formatted result to an output file.

## Features

- **Tag-based transformations** applied to the preceding word(s):
  - `(hex)` — replace the previous (hexadecimal) word with its decimal value — `1E (hex)` → `30`
  - `(bin)` — replace the previous (binary) word with its decimal value — `10 (bin)` → `2`
  - `(up)` — uppercase the previous word — `go (up)` → `GO`
  - `(low)` — lowercase the previous word — `SHOUT (low)` → `shout`
  - `(cap)` — capitalize the previous word — `bridge (cap)` → `Bridge`
  - `(up, n)` / `(low, n)` / `(cap, n)` — apply the transform to the previous *n* words
- **Punctuation formatting** — fixes spacing around `.` `,` `!` `?` `:` `;` and groups such as `...` and `!?`
- **Quote handling** — attaches `'single quotes'` to the words they wrap
- **`a` → `an`** correction before words beginning with a vowel or `h`
- **ASCII validation** — rejects input files containing non-English characters

## Tech stack

- **Go 1.24** — standard library only, no external dependencies

## Project structure

```
.
├── Main/                  # CLI entry point (package main)
│   └── main.go
├── processAll.go          # orchestrates all transformations
├── processTags.go         # (up) (low) (cap) (hex) (bin)
├── processPuncs.go        # punctuation spacing
├── processApostrophes.go  # quote attachment
├── processAAn.go          # a/an correction
├── isASCII.go             # input validation
└── go.mod
```

## Getting started

### Prerequisites
- [Go](https://go.dev/dl/) 1.24 or newer

### Build & run
```bash
# build the binary
go build -o go-reloaded ./Main

# run:  go-reloaded <input.txt> <output.txt>
./go-reloaded Main/sample.txt Main/result.txt
```

Or run without building:
```bash
go run ./Main input.txt output.txt
```

### Example
Input:
```
it (cap) was the best of times (up) ...
```
Output:
```
It was the best of TIMES...
```

## About

Built as part of the **Reboot01 / 01 Edu** software-engineering curriculum.
