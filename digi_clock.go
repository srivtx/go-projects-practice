package main

import (
	"fmt"
	"time"
)

func get_time() {
	for {
		current_time := time.Now()
		fmt.Println(current_time.Format("15:04:05"))
		time.Sleep(1 * time.Second)
	}
}
