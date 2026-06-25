package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/vishesh3011/aiops-cli/internal/alert"
	"github.com/vishesh3011/aiops-cli/internal/approval"
	"github.com/vishesh3011/aiops-cli/internal/llm"
)

func main() {
	alertPath := flag.String("alert", "alerts/sample_alert.json", "Path to alert JSON file")
	autoApprove := flag.Bool("auto-approve", false, "Skip approval prompt (for CI use)")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env found, reading from env")
	}

	fmt.Printf("Parsing alert...")
	a, err := alert.ParseFromFile(*alertPath)
	if err != nil {
		log.Fatalf("Error parsing alert: %v", err)
	}

	fmt.Printf("Fetching AI recommendation...")
	rec, err := llm.GetRecommendation(a.ToPrompt())
	if err != nil {
		log.Fatalf("Error parsing recommendation: %v", err)
	}

	approved := false
	if *autoApprove {
		fmt.Println("Auto-approve enabled - skipping human gate")
		fmt.Println(rec)
		approved = true
	} else {
		approved, err = approval.RequestApproval(rec)
		if err != nil {
			log.Fatalf("Error during approval: %v", err)
		}
	}

	if approved {
		fmt.Println("Recommendation approved - loggin action")
		os.Exit(0)
	} else {
		fmt.Println("Recommendation denied - no action taken")
		os.Exit(1)
	}
}
