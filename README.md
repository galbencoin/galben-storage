# galben-storage

Defines the common immutable, ordered storage view interface for Galben.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/storage`).

## Features

- Generic key-value storage abstraction
- Independent views for insertions and deletions
- Ordered range iteration

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Build

Run from this repository directory:

```sh
go build ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
