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

	// FunCaptcha can only be solved with your own proxy
	proxy := &capmonster.Proxy{
		Type:     capmonster.ProxyHTTP,
		Address:  "123.45.67.89",
		Port:     8080,
		Login:    "username",
		Password: "password",
	}

	request := capmonster.FuncaptchaRequest{
		WebsiteURL:               "https://yourwebsite.com/page-with-funcaptcha",
		WebsitePublicKey:         "your-website-public-key",
		FuncaptchaAPIJSSubdomain: "your-funcaptcha-api-subdomain",
		Data:                     `{"blob":"your-blob-value"}`,
		UserAgent:                "userAgentPlaceholder",
		Proxy:                    proxy,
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
