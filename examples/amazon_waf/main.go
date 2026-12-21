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
	request := capmonster.AmazonWafChallengeRequest{
		WebsiteURL:      "https://yourwebsite.com/page-with-aws-waf",
		WebsiteKey:      "your-website-key",
		ChallengeScript: "your-challenge-script-url",
		CaptchaScript:   "your-captcha-script-url",
		Context:         "your-context",
		IV:              "your-iv",
		CookieSolution:  capmonster.Bool(false), // false (default): ExistingToken and CaptchaVoucher; true: cookies
	}

	// Example with your own proxy
	// Uncomment this block if you want to use your own proxy
	/*
		request = capmonster.AmazonWafChallengeRequest{
			WebsiteURL:      "https://yourwebsite.com/page-with-aws-waf",
			WebsiteKey:      "your-website-key",
			ChallengeScript: "your-challenge-script-url",
			CaptchaScript:   "your-captcha-script-url",
			Context:         "your-context",
			IV:              "your-iv",
			CookieSolution:  capmonster.Bool(false), // false (default): ExistingToken and CaptchaVoucher; true: cookies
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

	// For CookieSolution = false (default)
	fmt.Println("ExistingToken:", solution.String("existing_token"))
	fmt.Println("CaptchaVoucher:", solution.String("captcha_voucher"))

	// For CookieSolution = true use this instead:
	// fmt.Println("Cookies:", string(solution))
}
