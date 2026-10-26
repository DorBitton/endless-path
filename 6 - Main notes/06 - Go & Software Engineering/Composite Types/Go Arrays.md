---
date: 2026-10-18 13:50
tags:
  - flashcards/go/arrays
  - go
  - programming
  - syntax
---
# Go Arrays

## 🧠 The Core Concept

- **Fixed-Size Contiguous Memory:** An array is a fixed-length sequence of elements of a single type stored in a single contiguous block of memory.
- **Size as Part of the Type:** In Go, the length of an array is a compile-time constant baked into its type. An array `[3]int` is an entirely distinct, incompatible type from `[4]int`. You cannot assign one to the other, nor can you pass a `[4]int` to a function expecting `[3]int`.
- **Value Semantics:** Arrays in Go are values, not references or pointers. Assigning an array to a new variable or passing an array into a function makes a full copy of every element.
- **Comparability:** Unlike slices, arrays can be compared directly using `==` and `!=` as long as their element type is comparable. Two arrays are equal only if their lengths match and all corresponding elements are equal.
- **Why Arrays Are Rare in Go:** Because functions cannot accept arrays of varying lengths, real-world Go code almost always relies on slices. Arrays primarily serve as the hidden backing memory for slices.

## 💻 Syntax & Minimal Example

```go
package main

import "fmt"

func main() {
	// Length inference with [...] and sparse index initialization (1..3 default to 0)
	counts := [...]int{0: 10, 4: 50}

	// Arrays copy by value: backup is an independent copy
	backup := counts
	backup[0] = 99

	// Direct comparison with ==
	isEqual := counts == backup // false

	fmt.Printf("len=%d counts[0]=%d backup[0]=%d equal=%t\n",
		len(counts), counts[0], backup[0], isEqual)
}
```

## ⚠️ Common Pitfalls (The "Gotchas")

- **Hidden Copy Overhead on Function Calls:** Passing an array `[1024]int` to a function copies all 1,024 elements onto the stack. If pass-by-reference behavior is needed, pass a slice or an explicit pointer (`*[1024]int`).
- **No Dynamic Sizing at Runtime:** The size cannot be defined by a variable. Writing `var size = 5; var arr [size]int` fails compilation.
- **Cannot Convert Across Array Sizes:** You cannot type-cast `[3]int` to `[4]int`. They are structurally incompatible types.

## 🔗 Connections (Mental Mapping)

- **Slices:** [[Go Slices]] (slices wrap arrays to provide dynamic length and pass-by-reference semantics).
- **Real-World Mental Model:** An array is a molded ice cube tray: the number of slots is fixed at the factory and cannot expand or contract.

## ⚡ Active Recall Flashcards

Why does Go treat [3]int and [4]int as completely distinct and incompatible types?::Array length is evaluated at compile time and is baked directly into the type definition

What happens in Go when an array is assigned to another variable or passed to a function?::Go copies the entire array byte-for-byte by value

How to declare an array literal in Go without writing its length manually?::`var arr = [...]int{1, 2, 3}` using ellipsis to let the compiler count elements

Can two arrays be compared directly with == in Go?::Yes, if their types and sizes match and their element type is comparable
