package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	alert := "disk 🔥 92%"

	// 1. Length in bytes (13)
	fmt.Println("Bytes:", len(alert))

	// 2. Length in characters / runes (10)
	fmt.Println("Characters:", utf8.RuneCountInString(alert))

	// 3. Each character with its starting byte position
	for bytePos, char := range alert {
		fmt.Printf("Byte %d: %c\n", bytePos, char)
	}
}
