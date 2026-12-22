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

	// FengkongCloudRequest does not use a proxy
	request := capmonster.FengkongCloudRequest{
		WebsiteURL: "https://yourwebsite.com/page-with-fengkongcloud",
		WebsiteKey: "your-website-key",
		UserAgent:  "userAgentPlaceholder",
		Metadata:   &capmonster.FengkongCloudMetadata{APIJsURL: "https://castatic.fengkongcloud.com/pr/vX.X.X/smcp.min.js"},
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
