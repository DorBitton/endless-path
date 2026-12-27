package main

import (
	"fmt"
)

var clusterName = "production"

func print(replicaCount int, imageName string, pausedFlag bool) {
	fmt.Printf("[%s] : replicaCount=%d , imageName='%s' , pausedFlag=%t \n",
		clusterName, replicaCount, imageName, pausedFlag)
}

func main() {
	var replicaCount int
	var imageName string
	var pausedFlag bool

	print(replicaCount, imageName, pausedFlag)

	replicaCount = 3
	imageName = "nginx:1.27"

	print(replicaCount, imageName, pausedFlag)
}
