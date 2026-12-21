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

	// HUNT can only be solved with your own proxy
	// Fingerprint mode: only apiGetLib is passed (generates the X-HD parameter)
	proxy := &capmonster.Proxy{
		Type:     capmonster.ProxyHTTP,
		Address:  "123.45.67.89",
		Port:     8080,
		Login:    "username",
		Password: "password",
	}

	request := capmonster.HuntCustomTaskRequest{
		WebsiteURL: "https://yourwebsite.com/page-with-hunt",
		Metadata: capmonster.HuntMetadata{
			APIGetLib: "https://yourwebsite.com/hd-api/external/apps/<app-hash>/api.js",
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
