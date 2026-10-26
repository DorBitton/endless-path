---
date: 2026-10-18 14:15
tags:
  - flashcards/go/slices
  - go
  - programming
  - syntax
  - sre
---
# Go Slices

## 🧠 The Core Concept

- **Dynamic View Over Backing Memory:** A slice is a lightweight, dynamically sized view over a contiguous **backing array**. Slices are the standard collection type across Go codebases and Kubernetes controllers.
- **The 3-Word Header:** Internally, a slice header is a struct of 3 machine words:
  1. **Pointer:** Points directly to the first accessible element in the backing array.
  2. **Length (`len`):** The number of elements currently stored and accessible in the slice.
  3. **Capacity (`cap`):** The total number of consecutive memory slots available in the backing array starting from the slice pointer.
- **Growth & Backing Array Reallocation:**
  - `append(slice, elements...)` adds items to the end of a slice.
  - If `len < cap`, `append` writes directly into the unused slots of the existing backing array and increments length.
  - If `len == cap`, the backing array is full. The Go runtime allocates a new, larger backing array, copies existing elements over, appends the new value, and updates the slice pointer to the new memory.
  - **The Reassignment Mandate:** Slice headers are passed by value. Because `append` operates on a copy of the slice header, you must always reassign the return value: `s = append(s, val)`.
- **Slicing Subslices & Shared Storage:**
  - Creating a subslice with `s[low:high]` (half-open range: includes `low`, excludes `high`) does *not* copy memory. Both slices share the same backing array. Modifying an element through one slice immediately mutates the other.
  - **Subslice Capacity Rule:** `cap(subslice) = cap(parent) - low`. The subslice inherits access to unused capacity in the parent's backing array beyond its own length.
  - **Full Slice Expression (Three-Index Slice):** Syntax `s[low:high:max]` limits the subslice's capacity to `max - low`. Setting `max == high` (e.g. `s[:2:2]`) sets `cap == len`, forcing any subsequent `append` on the subslice to allocate a brand-new backing array, preventing accidental overwrites of the parent slice.
- **Independent Duplication with `copy`:**
  - Syntax: `copied := copy(dst, src)`.
  - Duplicates data safely into an independent backing array.
  - **The Length Rule:** `copy` copies `min(len(dst), len(src))` elements. It is strictly bounded by **`len(dst)`**, not `cap(dst)`. If `dst` has length 0, 0 elements are copied.
- **Nil vs Empty Slices:**
  - `var s []int`: A `nil` slice (`len=0`, `cap=0`, `s == nil`). Has no backing array. The idiomatic default for unpopulated slices.
  - `s := []int{}`: An empty non-nil slice (`len=0`, `cap=0`, `s != nil`). Points to a zero-sized allocation. Used primarily for JSON serialization where an empty array `[]` is needed instead of `null`.

## 💻 Syntax & Minimal Example (Tricks & Idioms)

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	// 1. Shared backing array: subslice mutates parent elements in-place
	raw := []int{10, 20, 30, 40}
	sub := raw[1:3] // len 2, cap 3 (shares backing array)
	sub[0] = 99     // mutates raw[1]!

	// 2. Full slice expression (3-index): s[low:high:max] caps capacity to protect parent
	safe := raw[0:2:2]       // len 2, cap 2
	safe = append(safe, 888) // cap full: forces new allocation, leaves raw untouched

	// 3. copy(dst, src): bound strictly by len(dst), NOT cap(dst)!
	clone := make([]int, len(raw)) // must have length to receive data
	copied := copy(clone, raw)

	// 4. Shared memory mutation: clearing subslice zeroes parent elements
	clear(sub) // raw becomes [10 0 0 40]

	// 5. Standard equality comparison (Go 1.21+)
	isEqual := slices.Equal(clone, []int{10, 99, 30, 40})

	fmt.Printf("raw:%v safe:%v clone:%v copied:%d match:%t\n",
		raw, safe, clone, copied, isEqual)
}
```

## ⚠️ Common Pitfalls (The "Gotchas")

- **Subslice Append Overwrites Parent Memory:**
  - When taking a subslice `sub := parent[:2]`, `cap(sub)` extends to the end of `parent`'s backing array. Calling `append(sub, val)` writes into the parent's unused slots, silently overwriting parent elements (`parent[2]`).
  - *Fix:* Use the 3-index slice expression `parent[:2:2]` to lock `cap == len`, forcing `append` to allocate a fresh backing array.
- **`copy()` Into Zero-Length Destination:**
  - Calling `dst := make([]int, 0, len(src)); copy(dst, src)` copies 0 elements because `len(dst)` is 0. Capacity is ignored by `copy`.
  - *Fix:* Allocate destination with non-zero length: `make([]T, len(src))`.
- **Large Backing Array Memory Retention (SRE / Memory Leak):**
  - Taking a small subslice from a large buffer (`token := largeFileBuffer[:16]`) keeps the entire large buffer alive in RAM because the garbage collector cannot free an array as long as any slice points to it.
  - *Fix:* Use `copy()` to extract the small slice into a newly allocated independent slice, allowing the runtime garbage collector to reclaim the large buffer.
- **Appending to Non-Zero Length `make`:**
  - Initializing with `s := make([]int, 5)` populates 5 elements with `0`. Calling `s = append(s, 10)` appends after the zero values, creating `[0 0 0 0 0 10]` and triggering an unnecessary capacity doubling.
  - *Fix:* Use `make([]T, 0, cap)` for append workflows. Use `make([]T, len)` only for index assignment (`s[i] = val`) or as `copy()` destinations.
- **Slices Are Not Comparable with `==`:**
  - Writing `s1 == s2` fails compilation. The only valid comparison operator with a slice is `nil` (`s == nil`).
  - *Fix:* Use `slices.Equal(s1, s2)` (Go 1.21+) or `slices.EqualFunc` for custom element logic.
- **`clear()` Resets Elements, Not Length:**
  - Calling `clear(s)` sets all elements to their zero value (`0`, `""`, `nil`), but does not shrink `len` or free the backing array.

## 🔗 Connections (Mental Mapping)

- **Backing Arrays:** [[Go Arrays]] (the underlying contiguous array holding slice elements).
- **Variable Declarations & Zero Values:** [[Go Variable Declarations and Zero Values]] (nil slice zero value behavior).
- **Strings and Runes:** [[Go Strings and Runes]] (a string is an immutable slice of bytes under the hood).
- **Real-World Mental Model:** Think of a slice as an adjustable window looking onto a fixed table of items. It knows which item the window starts at (pointer), how many items are visible through the window (`len`), and how much table remains to the right before you need a bigger table (`cap`).
- **SRE & Kubernetes Context:** 
  - Sub-slice memory retention leaks often occur in log parsers and metric scrapers that slice small labels out of giant HTTP payloads.
  - High-throughput controllers reconcile large clusters. Pre-allocating slice capacity with `make([]T, 0, count)` eliminates repetitive allocations and garbage collection pauses when processing large object lists (`PodList`, `Endpoints`).

## ⚡ Active Recall Flashcards

What happens if you run append(s, 10) on a slice initialized with make([]int, 5)?::Appends 10 at index 5 after the five zero values ([0 0 0 0 0 10]) because append always adds after current length

Why does Go require reassigning the result of append (s = append(s, val))?::Go is call-by-value; append modifies a copy of the slice header and returns the updated copy

How to append one slice onto another in Go?::`s1 = append(s1, s2...)` using the variadic ellipsis operator

What is the difference between var s []int and s := []int{} in Go?::var s is a nil slice (s == nil); []int{} is an allocated empty slice (s != nil)

What does the built-in clear(s) function do to a slice in Go?::Resets all elements to their zero value while leaving length and capacity unchanged

Why does copy(dst, src) copy 0 elements when dst is declared as make([]int, 0, 10)?::copy is bounded strictly by len(dst), not cap(dst); dst must have length greater than 0 to receive elements

What is the formula for the capacity of a subslice s[low:high] taken from parent slice p?::cap(s) = cap(p) - low

How does a 3-index full slice expression s[low:high:max] protect a parent slice from append overwrites?::Setting max == high forces cap == len, ensuring any subsequent append allocates a new backing array instead of overwriting shared memory
