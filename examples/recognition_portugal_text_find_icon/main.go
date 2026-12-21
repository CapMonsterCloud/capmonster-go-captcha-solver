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
		ImagesBase64: []string{"your_image_base64"},
		Metadata: capmonster.RecognitionMetadata{
			Task:         "portugal_text_find_icon",
			TaskArgument: "Encontre o(a) avião.",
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
