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
			"your_image_1_base64",
			"your_image_2_base64",
			"your_image_3_base64",
			"your_image_4_base64",
			"your_image_5_base64",
			"your_image_6_base64",
			"your_image_7_base64",
			"your_image_8_base64",
			"your_image_9_base64",
		},
		Metadata: capmonster.RecognitionMetadata{
			Task:         "bls_3x3",
			TaskArgument: "123",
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
