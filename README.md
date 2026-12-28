# galben-storage

Defines the common immutable, ordered storage view interface for Galben.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/storage`).

## Features

- Generic key-value storage abstraction
- Independent views for insertions and deletions
- Ordered range iteration

## Interface

`View[V]` maps binary string keys to values of type `V`.

| Method | Behavior |
| --- | --- |
| `Get(key)` | Returns the value and whether the key exists. |
| `Put(key, value)` | Returns a new view with the key inserted or replaced. |
| `Delete(key)` | Returns a new view without the key. |
| `Range(start, end, visit)` | Visits keys in `[start, end)` in ascending order until `visit` returns false. |

Every edit returns an independent view and leaves the original unchanged. Stored values must be immutable, because views can share them.

`galben-storage-memory` implements this interface. `galben-state` uses it for account records and block headers.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.

The module has no dependencies. No sibling repositories or Go workspace are required to build it.

## Build

Run from this repository directory:

```sh
GOWORK=off go build ./...
```

This module only declares an interface and has no tests of its own. The implementation is tested in `galben-storage-memory`.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
