package main

import "fmt"

func main() {
	var allocatedCores int = 6
	var limitCores int64 = 16
	var isHighUsage bool

	usagePercent := float64(float64(allocatedCores) / float64(limitCores)) * 100

	if (usagePercent > 50.0) {
		isHighUsage = true
	} else {
		isHighUsage = false
	}

	fmt.Printf("availableCores:%d, usagePercent:%.2f, isHighUsage:%t", allocatedCores, usagePercent, isHighUsage)
}
