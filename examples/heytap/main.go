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

	// HeyTapRequest does not use a proxy
	request := capmonster.HeyTapRequest{
		WebsiteURL: "https://yourwebsite.com/page-with-heytap",
		WebsiteKey: "your-website-key",
		UserAgent:  "userAgentPlaceholder",
		Metadata:   &capmonster.HeyTapMetadata{APIServer: "captcha-sec.heytapmobi.com"},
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
