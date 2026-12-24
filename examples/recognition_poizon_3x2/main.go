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
			// The word image
			"your_word_image_base64",
			// Grid cells 1-6, left to right, top to bottom (the empty cell included)
			"your_cell_1_base64",
			"your_cell_2_base64",
			"your_cell_3_base64",
			"your_cell_4_base64",
			"your_cell_5_base64",
			"your_cell_6_base64",
		},
		Metadata: capmonster.RecognitionMetadata{
			Task: "poizon_3x2",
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
