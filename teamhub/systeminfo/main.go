package main

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

func main() {
	fmt.Println("========================")
	fmt.Println("TeamHub System Info")
	fmt.Println("========================")
	fmt.Println()

	fmt.Printf("OS: %s\n", runtime.GOOS)
	fmt.Printf("ARCH: %s\n", runtime.GOARCH)
	fmt.Println()

	fmt.Printf("Go: %s\n", strings.Split(runtime.Version(), "go")[1])
	fmt.Println()

	fmt.Printf("CPU: %d\n", runtime.NumCPU())
	fmt.Println()

	date := time.Now()
	fmt.Printf("Time:\n%s", date.Format(time.DateTime))
}
