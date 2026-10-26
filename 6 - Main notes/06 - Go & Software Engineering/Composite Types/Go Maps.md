---
date: 2026-10-20 11:50
tags:
  - flashcards/go/maps
  - go
  - programming
  - syntax
  - sre
---
# Go Maps

## 🧠 The Core Concept

- **Key-Value Hash Table:** A map is an unordered collection of key-value associations written as `map[KeyType]ValueType`.
- **Declaration & Initialization:**
  - `var m map[string]int`: The zero value is `nil` (`len == 0`, `m == nil`). No hash table buckets are allocated. Reading is safe; writing causes an immediate runtime panic.
  - `m := map[string]int{}`: Non-nil empty map literal (`len == 0`, `m != nil`). Safe for both reads and writes.
  - `m := make(map[string]int, capacity)`: Allocates initial hash table buckets for expected items to avoid runtime re-hashing and reallocation overhead as entries are added.
- **Key Type Rule (Comparability):**
  - Map keys **must be comparable types** (types supporting `==` and `!=`, such as `string`, `int`, `bool`, pointers, arrays, and structs containing only comparable fields).
  - Slices, maps, and functions cannot be used as map keys because they are not comparable.
- **Value Semantics on Lookup:**
  - Reading a missing key never errors or panics; it returns the **zero value** for the map's value type.
  - **The Comma-Ok Idiom:** Distinguishes between a key that is missing and a key explicitly set to the zero value:
    `val, ok := m["key"]` (if `ok` is `true`, key exists; if `ok` is `false`, key was never set).
- **Cleanup:**
  - `delete(m, key)`: Removes an entry and reduces `len(m)` by 1. Calling `delete` on a non-existent key or a `nil` map is a safe no-op.
  - `clear(m)`: Removes all entries and resets `len(m)` to 0 (unlike slices, where `clear` preserves `len`).
- **Map Equality:** Maps are not comparable with `==` (except checking `m == nil`). Use `maps.Equal(m1, m2)` from the standard library `maps` package (Go 1.21+) to compare contents.
- **Idiomatic Sets:** Go does not have a dedicated set type. Sets are implemented as `map[T]bool` or zero-allocation `map[T]struct{}` (since `struct{}` occupies 0 bytes of RAM).

## 💻 Syntax & Minimal Example

```go
package main

import (
	"fmt"
	"maps"
)

func main() {
	// 1. Preallocation with make
	counts := make(map[string]int, 10)
	counts["pods"] = 3

	// 2. Comma-ok lookup: tells zero value from missing key
	val, ok := counts["services"]
	fmt.Printf("services -> val:%d exists:%t\n", val, ok) // 0, false

	// 3. delete is a safe no-op on missing keys
	delete(counts, "nodes") // does not panic
	delete(counts, "pods")  // len drops to 0

	// 4. Equality check with standard library maps package
	m1 := map[string]int{"cpu": 2}
	m2 := map[string]int{"cpu": 2}
	fmt.Printf("matches: %t\n", maps.Equal(m1, m2)) // true

	// 5. Zero-byte Set implementation
	set := make(map[string]struct{})
	set["node-1"] = struct{}{}
	_, inSet := set["node-1"]
	fmt.Printf("node-1 in set: %t\n", inSet) // true

	// 6. clear empties map and resets len to 0
	clear(m1)
	fmt.Printf("cleared len: %d\n", len(m1)) // 0
}
```

## ⚠️ Common Pitfalls (The "Gotchas")

- **Writing to a `nil` Map Panics (SRE Production Crash):**
  - Declaring `var labels map[string]string` leaves it as `nil`. Running `labels["app"] = "web"` causes an unrecoverable runtime panic (`panic: assignment to entry in nil map`). Reading from a `nil` map (`val := labels["app"]`) is safe and returns `""`.
  - *Fix:* Always initialize with `make(map[K]V)` or `map[K]V{}` before writing, especially when constructing Kubernetes manifests or controller structs.
- **Hash Table Bucket Memory Retention (SRE Memory Leak):**
  - Calling `delete(m, key)` removes key-value pairs, but the Go runtime does **not** shrink or deallocate the allocated hash buckets. A map that grew to 1,000,000 entries and had 999,999 entries deleted still occupies the memory of 1,000,000 buckets in RAM.
  - *Fix:* Periodically reallocate a fresh map and copy active entries over to let the garbage collector free the old oversized bucket array.
- **Concurrent Map Mutation Panic:**
  - Standard Go maps are not concurrency-safe. Concurrent reads and writes across goroutines crash the entire process with `fatal error: concurrent map read and map write`.
  - *Fix:* Guard map access with `sync.RWMutex`, or use `sync.Map` for read-heavy cache patterns.
- **Slice as Key Compile Error:**
  - Writing `map[[]byte]string` fails compilation (`invalid map key type []byte`).
  - *Fix:* Use `string` as the key type instead (`map[string]string`), converting bytes via `string(b)`.

## 🔗 Connections (Mental Mapping)

- **Sequential Storage vs Hash Lookup:** [[Go Slices]] (ordered contiguous memory with capacity vs unordered hash buckets).
- **Comparable Types:** [[Go Predeclared Numeric and Boolean Types]] (rules governing types that support `==`).
- **Real-World Mental Model:** Think of a map as an office mail cubby wall. The label on each cubby must be distinct and comparable (a string or number). If the cubby wall was never built (`nil`), attempting to slide a letter into a slot drops it onto the floor and sets off the fire alarm (panic).
- **SRE & Kubernetes Context:**
  - Kubernetes API objects (`metav1.ObjectMeta`) store labels and annotations as `map[string]string`.
  - A common bug in custom controllers is forgetting to check whether `pod.Labels` is `nil` before adding an injected label (`pod.Labels["sidecar"] = "true"`), taking down the controller pod.

## ⚡ Active Recall Flashcards

What happens when you read from vs write to a nil map in Go?::Reading returns the zero value of the value type safely; writing causes an immediate runtime panic

How do you distinguish between a missing map key and a key explicitly assigned a zero value in Go?::Use the comma-ok idiom: val, ok := m[key]; ok is false if the key is absent

Why does calling delete(m, key) across millions of items fail to release memory back to the OS in Go?::delete removes entries but does not deallocate or shrink underlying hash table buckets; re-allocate a fresh map to release memory

What type constraint must all Go map keys satisfy, and why cannot slices be map keys?::Map keys must be comparable types (support ==); slices are not comparable so the compiler rejects them as keys

What is the difference in behavior between calling clear() on a slice versus a map in Go?::clear on a slice sets elements to zero values but preserves length; clear on a map removes all entries and resets length to 0
