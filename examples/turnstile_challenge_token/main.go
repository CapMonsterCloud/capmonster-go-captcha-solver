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

	// Basic example without a proxy
	// CapMonster Cloud uses its own proxies automatically
	request := capmonster.TurnstileChallengeTokenRequest{
		WebsiteURL: "https://yourwebsite.com/page-with-cf-challenge",
		WebsiteKey: "your-website-key",
		PageAction: "managed",
		UserAgent:  "userAgentPlaceholder",
		Data:       "your-data",
		PageData:   "your-page-data",
		// Optional: base64 of the <script> tag (with its content) that sets window._cf_chl_opt on the challenge page
		ChlOptScript: "your-base64-script-tag",
	}

	// Example with your own proxy
	// Uncomment this block if you want to use your own proxy
	/*
		request = capmonster.TurnstileChallengeTokenRequest{
			WebsiteURL: "https://yourwebsite.com/page-with-cf-challenge",
			WebsiteKey: "your-website-key",
			PageAction: "managed",
			UserAgent:  "userAgentPlaceholder",
			Data:       "your-data",
			PageData:   "your-page-data",
			// Optional: base64 of the <script> tag (with its content) that sets window._cf_chl_opt on the challenge page
			ChlOptScript: "your-base64-script-tag",
			Proxy: &capmonster.Proxy{
				Type:     capmonster.ProxyHTTP,
				Address:  "123.45.67.89",
				Port:     8080,
				Login:    "username",
				Password: "password",
			},
		}
	*/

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
