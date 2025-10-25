package main

import (
    "fmt"
    "time"
)

func main() {
    for {
        fmt.Println("Go utility is running...")
        time.Sleep(5 * time.Second)
    }
}

