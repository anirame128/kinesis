package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"google.golang.org/genai" // Official 2026 SDK
	"github.com/anirame128/vibe-sre/internal/aws"
	"github.com/anirame128/vibe-sre/internal/daytona"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	// Initialize Gemini Client
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GEMINI_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("🚀 Vibe-SRE (Gemini 3 Edition) initialized.")

	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		log.Fatal("INSTANCE_ID is not set in the .env file.")
	}

	for {
		// 1. Get REAL metrics from the Eyes
        cpu, err := aws.GetCPUUsage(instanceID)
        if err != nil {
            fmt.Printf("❌ AWS Metrics Error: %v\n", err)
            time.Sleep(10 * time.Second)
            continue
        }
		
		vibeData := fmt.Sprintf("CPU Usage: %.2f%%", cpu)
        fmt.Printf("\n🔍 [Watchtower] Live Vibe: %s\n", vibeData)

		// Corrected Model ID: gemini-3-flash-preview
		if cpu > 1.0 {
			fmt.Println("🧠 [Analyst] Vibe is off. Asking Gemini for a fix...")
	
			// Tell Gemini to ONLY give the bash command
			prompt := fmt.Sprintf("You are an expert SRE. Provide ONLY the raw bash command to resolve this: %s. No explanations, no markdown.", vibeData)
			log.Printf("[Gemini] prompt: %s", prompt)

			result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", genai.Text(prompt), nil)
			if err != nil {
				log.Printf("[Gemini] GenerateContent error: %v", err)
			} else if result == nil || len(result.Candidates) == 0 {
				log.Printf("[Gemini] no candidates in result (raw): %+v", result)
			} else {
				// Use result.Text() to get plain text; Parts[0] is a struct, not a string
				raw := result.Text()
				log.Printf("[Gemini] raw output: %q", raw)
			}

			if err == nil && result != nil && len(result.Candidates) > 0 {
				fixCommand := strings.TrimSpace(result.Text())
				log.Printf("[Main] fix command from Gemini: %q", fixCommand)

				// 🔥 NEW: Trigger the Hands
				simulationResult, err := daytona.RunFixSimulation(ctx, fixCommand)
				if err != nil {
					fmt.Printf("❌ Daytona Simulation Error: %v\n", err)
					log.Printf("[Main] simulation err (full): %+v | output len=%d", err, len(simulationResult))
					if simulationResult != "" {
						fmt.Printf("[Main] simulation stdout/stderr: %s\n", simulationResult)
					}
				} else {
					fmt.Println(simulationResult)
				}
			}
		}

        // CloudWatch updates every 1-5 mins, so checking every 30s is plenty
        time.Sleep(30 * time.Second)
	}
}