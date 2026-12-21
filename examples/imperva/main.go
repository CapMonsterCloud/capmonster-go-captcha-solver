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

	// Imperva (Incapsula) can only be solved with your own proxy
	proxy := &capmonster.Proxy{
		Type:     capmonster.ProxyHTTP,
		Address:  "123.45.67.89",
		Port:     8080,
		Login:    "username",
		Password: "password",
	}

	request := capmonster.ImpervaCustomTaskRequest{
		WebsiteURL: "https://yourwebsite.com/page-with-imperva",
		Metadata: capmonster.ImpervaMetadata{
			IncapsulaScriptURL: "_Incapsula_Resource?SWJIYLWA=1234567890abcdef1234567890abcdef",
			IncapsulaCookies:   "incap_ses_1234_5678901=testSessionValue1234567890abcdef==; visid_incap_5678901=testVisitorValue1234567890abcdef==;",
		},
		UserAgent: "userAgentPlaceholder",
		Proxy:     proxy,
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
