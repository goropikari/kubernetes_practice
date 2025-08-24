package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func get(url string) {
	for {
		resp, err := http.Get(url)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer resp.Body.Close()

		_, err = io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Error reading body:", err)
			return
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <URL>")
		return
	}
	url := os.Args[1]

	for range 5 {
		go get(url)
	}

	time.Sleep(3600 * time.Second)
}
