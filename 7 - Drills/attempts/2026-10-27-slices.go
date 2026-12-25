package main

import (
	"fmt"
)

func main() {
	pods := make([]string, 0, 4)

	pods = append(pods, "web-1", "web-2", "cache-1")

	fmt.Printf("pods: %s, len: %d, cap: %d\n", pods, len(pods), cap(pods))
}
