// Package storage describes immutable ordered views. Keys are binary strings.
// Stored values must be immutable. Every edit returns an independent view.
package storage

type View[V any] interface {
	Get(key string) (V, bool)
	Put(key string, value V) View[V]
	Delete(key string) View[V]
	// Range visits [start,end) in ascending order until visit returns false.
	Range(start, end string, visit func(string, V) bool)
}
