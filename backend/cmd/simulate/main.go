package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	target := flag.String("target", "http://localhost:8080/api/v1/signals", "ingestion endpoint")
	input := flag.String("input", "../samples/failure-burst.json", "path to sample signal JSON")
	flag.Parse()

	body, err := os.ReadFile(*input)
	if err != nil {
		panic(err)
	}

	request, err := http.NewRequest(http.MethodPost, *target, bytes.NewReader(body))
	if err != nil {
		panic(err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	output, _ := io.ReadAll(response.Body)

	fmt.Printf("status=%s\n%s\n", response.Status, output)
}
