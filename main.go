package main

import (
	"flag"
	"fmt"
	"github-user-activity/github"
	"github-user-activity/utils"
	"log"
	"os"
)

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) != 1 {
		fmt.Println("please provide exactly one argument: the github username")
		os.Exit(1)
	}
	username := args[0]

	events, err := github.GetEvents(username)
	if err != nil {
		log.Fatalf("Erro fetching events: %v", err)
	}
	if len(events) == 0 {
		fmt.Printf("No recent events found for user %s. \n", username)
		return
	}
	for _, event := range events {
		fmt.Println(utils.FormatEvent(event))
	}

}
