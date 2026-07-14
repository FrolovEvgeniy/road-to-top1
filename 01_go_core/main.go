package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	fmt.Println("Время: ", time.Now())
	fmt.Println("Версия: ", runtime.Version())
	fmt.Println("Число логических процессоров: ", runtime.NumCPU())
}
