package main

import (
	"context"
	"fmt"
)

func main() {
	initTracer(context.Background())
	fmt.Println("hello")
}
