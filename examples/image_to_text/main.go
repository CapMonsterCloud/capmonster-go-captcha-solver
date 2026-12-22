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

	// ImageToTextRequest does not use a proxy
	// Specify the path to the captcha image file
	request, err := capmonster.ImageToTextFromFile("image.png")
	if err != nil {
		log.Fatal(err)
	}

	// Optionally set additional parameters
	request.CapMonsterModule = capmonster.ModuleGoogle
	request.RecognizingThreshold = capmonster.Int(80)
	request.Case = capmonster.Bool(true)
	request.Numeric = capmonster.Bool(false)
	request.Math = capmonster.Bool(false)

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
