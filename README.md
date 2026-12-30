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

## Flow

```text
view  -- Put(key, value) --> view'     view is still valid and unchanged
view' -- Delete(key) ------> view''    each result is a new version
```

The caller keeps the version that it wants. Going back to an earlier state means using the earlier view again.

## Ports and adapters

`View[V]` is a port. State code depends on it and does not know how the entries are stored.

| Side | Module | Role |
| --- | --- | --- |
| Consumer | `galben-state` | Holds account records and block headers in views |
| Adapter | `galben-storage-memory` | Immutable AVL tree, created with `memory.New[V]()` |

A new adapter must return independent views, iterate in ascending byte order and accept concurrent reads. `galben-storage-disk` is not an adapter of this port. It persists the records of a finished state through the `Record` type of `galben-state`.

## Example

Code written against the port works with any adapter:

```go
package storage_test

import "galben.org/node/internal/storage"

// countRange counts the keys in [start,end).
func countRange[V any](v storage.View[V], start, end string) int {
	n := 0
	v.Range(start, end, func(string, V) bool {
		n++
		return true
	})
	return n
}
```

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
