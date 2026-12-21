package main

import (
	"context"
	"fmt"
	"log"
	"os"

	capmonster "github.com/CapMonsterCloud/capmonster-go-captcha-solver/v2"
)

func main() {
	// The API key is read from the CAPMONSTER_API_KEY environment variable
	client := capmonster.New(os.Getenv("CAPMONSTER_API_KEY"))
	ctx := context.Background()

	// RecognitionComplexImageTaskRequest does not use a proxy
	request := capmonster.RecognitionComplexImageTaskRequest{
		ImagesBase64: []string{
			"background_base64",
			"ring_base64",
			"circle_base64",
		},
		Metadata: capmonster.RecognitionMetadata{
			Task: "oocl_rotate_double_new",
		},
	}

	// Optionally check the balance
	balance, err := client.GetBalance(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Balance:", balance)

	solution, err := client.Solve(ctx, request)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Solution:", string(solution))
}
