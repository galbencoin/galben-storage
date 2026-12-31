# galben-storage

Defines the common immutable, ordered storage view interface for Galben, and publishes and reads its private files.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/storage`).

## Features

- Generic key-value storage abstraction
- Independent views for insertions and deletions
- Ordered range iteration
- Atomic publication and checked reading of private files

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

## Private files

The `files` package (`galben.org/node/internal/storage/files`) handles the small files that hold keys, seeds and wallets.

| Function | Behavior |
| --- | --- |
| `Publish(path, prefix, data, replace)` | Writes and syncs a temporary file with mode 0600, places it under `path` in one step and syncs the directory. Without `replace`, an existing file is kept and the error matches `fs.ErrExist`. |
| `CreatePrivate(path)` | Creates an empty private file, opened to append. If the file exists, the error matches `fs.ErrExist`. |
| `StatPrivate(path)` | Describes a private file without opening it or following links. |
| `ReadPrivate(path, minimum, maximum)` | Reads a complete file within the size limits. It checks the type and the permissions before and after opening it. |
| `SyncDir(path)` | Persists the entries of a directory. It is a no-op on Windows. |

- `ErrPrivate` reports a file that is not regular, that other users can access or that was replaced while it was being opened.
- `ErrSize` reports a file outside the accepted sizes.
- `Publish` also reports whether `path` already holds the new data. If the result is true and there is an error, a power failure could still undo the publication.
- The caller must clear the data that it reads and keep the directory under its control.
- Windows has no permission bits, so there the access control list replaces them. New files give access only to the current user, `SYSTEM` and `Administrators`. A file that belongs or gives access to anyone else returns `ErrPrivate`. The volume must support access control lists, like NTFS.
- Windows cannot synchronize directories, so `Publish` asks it to write the move to disk before returning. It retries for one second if another program, such as an antivirus, has the file open.

`galben-storage-blockfile`, `galben-p2p-discovery` and `galben-node` use this package. `galben-wallet` and `galben-daemon` reach it through `galben.org/node/walletapi`.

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

The only dependency is `golang.org/x/sys`, which only the Windows code uses. No sibling repositories or Go workspace are required to build the module.

## Build

Run from this repository directory:

```sh
GOWORK=off go build ./...
```

## Testing

Run from this repository directory:

```sh
GOWORK=off go test ./...
```

The tests cover the `files` package. `platform_windows_test.go` checks the access control lists and only runs on Windows. The `View` interface is tested through its implementation in `galben-storage-memory`.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
