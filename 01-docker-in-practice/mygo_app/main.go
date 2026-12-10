package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) > 0 {
		fmt.Printf("Starting server on port :%s", args[0])
		http.ListenAndServe(":"+args[0], nil)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello Go!")
	})

	fmt.Println("Starting server on port: 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
