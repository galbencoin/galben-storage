// Package storage describes immutable ordered views. Keys are binary strings.
// Stored values must be immutable. Every edit returns an independent view.
package storage

// View is the port that state code depends on. Implementations decide how the
// entries are held, and galben-storage-memory provides the default adapter.
type View[V any] interface {
	Get(key string) (V, bool)
	Put(key string, value V) View[V]
	Delete(key string) View[V]
	// Range visits [start,end) in ascending order until visit returns false.
	// No end value denotes an unbounded range. For example, "\xff" excludes
	// all keys starting with byte 0xff.
	Range(start, end string, visit func(string, V) bool)
}
