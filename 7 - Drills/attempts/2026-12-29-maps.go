package main

import (
	"fmt"
)

func main() {
	pods := make(map[string]int)
	pods["web-0"] = 2
	pods["api-0"] = 0

	val, ok := pods["api-0"]
	fmt.Printf("api-0 -> restarts:%d exists:%t\n", val, ok) // 0, false

	val2, ok := pods["db-0"]
	fmt.Printf("db-0 -> restarts:%d exists:%t\n", val2, ok)

	delete(pods, "api-0")

	fmt.Printf("Pods left: %d\n", len(pods))
}
