# go-lab-atlas

Structured Go (Golang) learning lab organized in natural alphabetical order matching the progression from core fundamentals to concurrency and runtime internals.

## Learning Roadmap

| Folder | Topics Covered |
| --- | --- |
| `basics/` | Introduction, variables, constants, and primitive types |
| `control-flow/` | Conditionals, `switch`, and `for` loops |
| `data-structures/` | Arrays, slices, and maps |
| `error-handling/` | `error` interface, error wrapping, and custom error types |
| `functions/` | Functions, multiple returns, variadic parameters, `defer`, and closures |
| `generics/` | Type parameters, comparable types, and custom constraints |
| `interfaces-and-structs/` | Structs, methods, composition, and interface contracts |
| `memory-and-pointers/` | Pointers, value vs reference semantics, and escape behavior |
| `modules-and-tooling/` | Local development, `go.mod`, packages, formatting, and testing |
| `runtime-and-concurrency/` | Goroutines, channels, mutexes, race detection, and Go runtime facts |

## Commands

Run tests and checks from the repository root:

```bash
go test -race ./...
go vet ./...
gofmt -w .
```
