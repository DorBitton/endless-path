---
date: 2026-10-26 11:00
tags:
  - flashcards/go/structs
  - go
  - programming
  - syntax
  - sre
---
# Go Structs

## 🧠 The Core Concept

- **Heterogeneous Data Grouping:** A struct is a composite type that bundles related fields of potentially different types under a single named or anonymous definition.
- **Declaration & Zero Values:**
  - `var p person`: Every field is automatically initialized to its respective zero value (numbers to `0`, strings to `""`, booleans to `false`, pointers/slices/maps to `nil`). Unlike maps and slices, a struct variable declared with `var` is not `nil`; it is an allocated, ready-to-use struct value.
  - `p := person{}`: Empty struct literal. Functionally identical to `var p person`.
- **Initialization Styles:**
  - **Keyed literal (Idiomatic):** `p := person{Name: "Alice", Age: 30}`. Field order does not matter. Omitted fields default to their zero values. Resilient to future struct field additions.
  - **Unkeyed literal (Positional):** `p := person{"Alice", 30}`. Brittle. Requires a value for every field in the exact declaration order. Breaks immediately if fields are added or reordered.
- **Field Access:** Accessed via dot notation for both reads and writes (`p.Name = "Bob"`, `fmt.Println(p.Name)`).
- **Anonymous Structs:**
  - A struct defined without a standalone `type` name, tied directly to a variable declaration.
  - Common in two major scenarios:
    1. Unmarshaling or marshaling external payloads (JSON, YAML, Protocol Buffers) where the shape is only needed locally.
    2. Table-driven test cases where test inputs and expected outputs are bundled together.
- **Struct Comparability Rules (`==` and `!=`):**
  - **Field Comparability:** A struct is comparable with `==` if and only if **all its fields** are comparable types (`string`, `int`, `bool`, float, array, pointer).
  - **Incomparable Fields:** If a struct contains a slice, map, or function, using `==` triggers an immediate compiler error. Go does not allow operator overloading to customize `==`.
  - **Type Equality:** Two different named struct types cannot be compared directly with `==`, even if their fields are identical.
  - **Type Conversion:** You can convert an instance of named struct `A` to named struct `B` (`B(a)`) if and only if both structs have the **same field names, types, and declaration order**.
  - **The Anonymous Struct Exception:** If at least one operand is an anonymous struct, Go allows direct comparison (`==`) and direct assignment (`=`) without explicit type conversion, provided the field names, types, and declaration order match.

## 💻 Syntax & Minimal Example

```go
package main

import "fmt"

type Point struct {
	X int
	Y int
}

type Vector struct {
	X int
	Y int
}

func main() {
	// 1. Keyed literal initialization
	p1 := Point{X: 10, Y: 20}
	p2 := Point{X: 10, Y: 20}

	// 2. Struct equality when all fields are comparable
	fmt.Printf("p1 == p2: %t\n", p1 == p2) // true

	// 3. Different named types require explicit conversion
	v := Vector{X: 10, Y: 20}
	// fmt.Println(p1 == v) // COMPILE ERROR: mismatched types Point and Vector
	fmt.Printf("p1 == Point(v): %t\n", p1 == Point(v)) // true

	// 4. Anonymous struct comparison requires no conversion
	anon := struct {
		X int
		Y int
	}{X: 10, Y: 20}
	fmt.Printf("p1 == anon: %t\n", p1 == anon) // true
}
```

## ⚠️ Common Pitfalls (The "Gotchas")

- **Structs with Slices or Maps Break `==` (SRE / Testing Trap):**
  - If a struct has even one slice (e.g., `Tags []string`) or map field, writing `a == b` fails compilation with `invalid operation: a == b (struct containing []string cannot be compared)`.
  - *Fix:* In production code, compare individual fields manually, or use `slices.Equal` / `maps.Equal`. In unit tests, use `cmp.Diff` (from `github.com/google/go-cmp/cmp`) or `reflect.DeepEqual`.
- **Field Order Blocks Type Conversion:**
  - Even if two structs share identical field names and types, declaring them in a different order prevents type conversion.
  - Example: converting between `struct{ X, Y int }` and `struct{ Y, X int }` results in `cannot convert (variable of type ...)`.
- **Pass-by-Value Memory Copies:**
  - Structs in Go are value types. Passing a large struct as a function parameter copies every byte of the struct into the function's stack frame.
  - *Fix:* Pass pointers (`*MyStruct`) for large structs or when the function must mutate the original struct state.
- **Memory Padding and Alignment Overhead:**
  - On 64-bit systems, Go aligns struct fields along word boundaries (typically 8 bytes). Interleaving small types with large types can cause significant hidden memory padding.
  - Example: A struct with `bool` (1 byte), `int64` (8 bytes), and `bool` (1 byte) consumes 24 bytes in RAM due to 14 bytes of padding. Reordering fields by size descending (`int64`, `bool`, `bool`) reduces memory consumption to 16 bytes.
- **Kubernetes Controller Spec Equality:**
  - Kubernetes controllers frequently check whether an observed resource specification matches the desired specification. Because resource specs contain slices and maps, controllers cannot use `==`.
  - *Fix:* Cloud-native controllers rely on semantic deep comparison utilities (such as `apiequality.Semantic.DeepEqual`) to prevent infinite reconcile loops triggered by false inequality.

## 🔗 Connections (Mental Mapping)

- **Contiguous Memory vs Reference Storage:** [[Go Arrays]] (fixed length contiguous blocks) and [[Go Slices]] (dynamic reference wrappers over backing arrays).
- **Lookup Tables:** [[Go Maps]] (hash-based key-value storage; comparable structs can serve as map keys).
- **Data Types & Zero Values:** [[Go Variable Declarations and Zero Values]] and [[Go Predeclared Numeric and Boolean Types]].
- **Real-World Mental Model:** Think of a struct as a rigid plastic sorting tray with labeled compartments. If every compartment holds a solid item (a number, a word, a switch), you can set two trays side by side and instantly see if they are identical (`==`). If any compartment holds a dynamic, expandable folder (`slice`) or an address book (`map`), the tray scanner refuses to evaluate it automatically.
- **SRE & Kubernetes Context:**
  - Every Kubernetes API resource (`Pod`, `Deployment`, `ConfigMap`) is modeled as a Go struct with metadata, spec, and status sub-structs.
  - Struct tags (`json:"spec,omitempty"`) instruct serializes how to translate between YAML manifests and Go structs.

## ⚡ Active Recall Flashcards

When is a struct comparable using the == operator in Go?::When all of its fields are comparable types (contains no slices, maps, or functions)

What three attributes must match between two struct types to permit explicit type conversion?::Field names, field types, and declaration order

Why does Go allow direct comparison between a named struct and an anonymous struct without type conversion?::Anonymous structs have no distinct named type identity, so Go checks structural equivalence directly

Why do Kubernetes controllers and test suites use deep equality helpers instead of == to compare resource specs?::Spec structs contain slices and maps, which cannot be compared using the == operator
