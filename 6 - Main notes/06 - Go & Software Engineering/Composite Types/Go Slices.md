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

- **Dynamic View Over Memory:** A slice is not an array itself. It is a lightweight 3-word data structure that points to a contiguous **backing array**:
  1. **Pointer:** Memory address of the first accessible element.
  2. **Length (`len`):** Number of elements currently in the slice.
  3. **Capacity (`cap`):** Number of elements in the backing array from the pointer to the end of the array.
- **Slice Types (`[]T`):** A slice can hold any type `T`. It is never limited to `int`:
  - `[]string`: Slice of strings (e.g. usernames, URLs, pod names).
  - `[]int`, `[]int64`, `[]float64`: Slices of numbers.
  - `[]byte`: Slice of bytes (standard across Go for I/O, file reading, and network packets).
  - `[]bool`: Slice of booleans.
  - `[]Pod` or `[]*Pod`: Slices of custom struct instances or pointers.
  - `[][]string`: Slice of slices (multi-dimensional).
- **Proper Allocation with `make`:**
  - `make([]T, length)`: Pre-allocates elements initialized to their zero value (`cap == length`). Use this when writing to specific indices (`s[i] = val`).
  - `make([]T, 0, capacity)`: Pre-allocates a backing array of size `capacity` with starting length `0` (e.g. `make([]string, 0, 10)`). Use this when appending in a loop to eliminate reallocations.
- **Dynamic Growth with `append`:**
  - `append(s, val)` appends to the end. Always reassign: `s = append(s, val)` because Go passes slice headers by value.
  - If `len < cap`, `append` writes to the existing backing array.
  - If `len == cap`, Go allocates a larger backing array, copies the data over, and updates the pointer.
- **Subslicing & Shared Storage:**
  - Taking a subslice `s[low:high]` creates a new header sharing the same backing array. Changing elements in the subslice mutates the parent.
  - Three-index slicing `s[low:high:max]` locks the subslice capacity to `max - low`. This forces `append` to allocate a fresh array instead of overwriting the parent.
- **Independent Duplication with `copy`:**
  - `copy(dst, src)` copies elements from `src` to `dst`.
  - Crucial rule: `copy` is bounded by `min(len(dst), len(src))`. `dst` must have length greater than 0, or nothing is copied.

## 💻 Syntax & Minimal Example

```go
// 1. Any type can be a slice ([]T)
var names []string              // nil slice of strings: len=0, cap=0, names == nil
var numbers []int               // nil slice of ints: len=0, cap=0, numbers == nil
var payload []byte              // nil slice of bytes (standard for I/O and networking)

// 2. Initializing with values (slice literals)
fruits := []string{"apple", "banana", "cherry"}
ports := []int{80, 443, 8080}

// 3. Allocating with make()
// Pattern A: make([]T, 0, cap) - empty slice with preallocated memory buffer.
// The 80% idiomatic choice for appending in loops without heap reallocation overhead.
users := make([]string, 0, 10)  // len=0, cap=10, users == []

// Pattern B: make([]T, len) - pre-populates with zero values ("" for string, 0 for int).
// Use only when assigning directly by index: slots[i] = val.
slots := make([]string, 3)      // ["", "", ""], len=3, cap=3

// 4. Reading and writing by index
first := fruits[0]              // "apple"
fruits[1] = "blackberry"        // modifies index 1 in place

// 5. Appending elements (always reassign: s = append(s, ...))
names = append(names, "alice")                     // append a single item
names = append(names, "bob", "carol")              // append multiple items
names = append(names, []string{"dan", "eve"}...)   // append another slice using variadic "..."

// 6. Looping over a slice (the 80% daily pattern)
for i, fruit := range fruits {
    // i is the index (int), fruit is the element (string)
}

for _, fruit := range fruits {
    // discard index with blank identifier _, use element only
}

// 7. Slicing ranges: s[low:high] (extracts from index low up to high-1)
firstTwo := fruits[:2]          // indices 0 and 1: ["apple", "blackberry"]
fromIndexOne := fruits[1:]      // index 1 to end:  ["blackberry", "cherry"]
middle := fruits[1:3]           // indices 1 and 2: ["blackberry", "cherry"]

// 8. Copying slices: copy(dst, src)
// Destination MUST already have length (len(dst) > 0), not just capacity!
backup := make([]string, len(fruits))
copy(backup, fruits)            // creates an independent copy with its own backing array
```

## ⚠️ Common Pitfalls (The "Gotchas")

- **Appending to Non-Zero Length `make`:**
  - Initializing with `s := make([]int, 5)` populates 5 elements with `0`. Calling `s = append(s, 10)` appends at index 5, creating `[0 0 0 0 0 10]` and triggering an unnecessary capacity reallocation.
  - *Fix:* Use `make([]T, 0, cap)` for append workflows. Use `make([]T, len)` only for index assignment (`s[i] = val`) or as `copy()` destinations.
- **`copy()` Into Zero-Length Destination:**
  - Calling `dst := make([]int, 0, len(src)); copy(dst, src)` copies 0 elements because `len(dst)` is 0. Capacity is ignored by `copy`.
  - *Fix:* Allocate destination with non-zero length: `make([]T, len(src))`.
- **Subslice Append Overwrites Parent Memory:**
  - When taking a subslice `sub := parent[:2]`, `cap(sub)` extends to the end of `parent`'s backing array. Calling `append(sub, val)` writes into the parent's unused slots, silently overwriting parent elements (`parent[2]`).
  - *Fix:* Use the 3-index slice expression `parent[:2:2]` to lock `cap == len`, forcing `append` to allocate a fresh backing array.
- **Large Backing Array Memory Retention (SRE / Memory Leak):**
  - Taking a small subslice from a large buffer (`token := largeFileBuffer[:16]`) keeps the entire large buffer alive in RAM because the garbage collector cannot free an array as long as any slice points to it.
  - *Fix:* Use `copy()` to extract the small slice into a newly allocated independent slice, allowing the runtime garbage collector to reclaim the large buffer.
- **Slices Are Not Comparable with `==`:**
  - Writing `s1 == s2` fails compilation. The only valid comparison operator with a slice is `nil` (`s == nil`).
  - *Fix:* Use `slices.Equal(s1, s2)` (Go 1.21+) or `slices.EqualFunc` for custom element logic.
- **`clear()` Resets Elements, Not Length:**
  - Calling `clear(s)` sets all elements to their zero value (`0`, `""`, `nil`), but does not shrink `len` or free the backing array.

## 🔗 Connections (Mental Mapping)

- **Backing Arrays:** [[Go Arrays]] (the underlying contiguous array holding slice elements).
- **Variable Declarations & Zero Values:** [[Go Variable Declarations and Zero Values]] (nil slice zero value behavior).
- **Strings and Runes:** [[Go Strings and Runes]] (a string is an immutable slice of bytes under the hood).
- **Real-World Mental Model:** Think of a slice as an adjustable window looking onto a fixed table of items. The pointer is where the window starts, `len` is how many items you can see through the window, and `cap` is how far the table goes to the right before you need to buy a bigger table.
- **SRE & Kubernetes Context:** 
  - Sub-slice memory retention leaks often occur in log parsers and metric scrapers that slice small labels out of giant HTTP payloads.
  - High-throughput controllers reconcile large clusters. Pre-allocating slice capacity with `make([]T, 0, count)` eliminates repetitive allocations and garbage collection pauses when processing large object lists (`PodList`, `Endpoints`).

## ⚡ Active Recall Flashcards

What happens if you run append(s, 10) on a slice initialized with make([]int, 5)?::Appends 10 at index 5 after the five zero values ([0 0 0 0 0 10]) because append always adds after current length

Why does Go require reassigning the result of append (s = append(s, val))?::Go is call-by-value; append modifies a copy of the slice header and returns the updated copy

How do you append one slice onto another in Go?::`s1 = append(s1, s2...)` using the variadic ellipsis operator

What is the difference between var s []int and s := []int{} in Go?::var s is a nil slice (s == nil); []int{} is an allocated empty slice (s != nil)

What does the built-in clear(s) function do to a slice in Go?::Resets all elements to their zero value while leaving length and capacity unchanged

Why does copy(dst, src) copy 0 elements when dst is declared as make([]int, 0, 10)?::copy is bounded strictly by len(dst), not cap(dst); dst must have length greater than 0 to receive elements

What is the formula for the capacity of a subslice s[low:high] taken from parent slice p?::cap(s) = cap(p) - low

How does a 3-index full slice expression s[low:high:max] protect a parent slice from append overwrites?::Setting max == high forces cap == len, ensuring any subsequent append allocates a new backing array instead of overwriting shared memory
