package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

// loadEnvFile loads environment variables from .env file
func loadEnvFile() {
	file, err := os.Open(".env")
	if err != nil {
		// .env file doesn't exist, that's okay
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}
		
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			os.Setenv(key, value)
		}
	}
}

func main() {
	// Load .env file if it exists
	loadEnvFile()
	
	// --- Best Practice: Load API Key from Environment Variable ---
	// This prevents exposing your secret key in the source code.
	apiKey := os.Getenv("PLTEXT_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: PLTEXT_API_KEY environment variable not set.")
	}

	// The content you want to check.
	content := "Simply paste your text and click Check Plagiarism to make sure your text is original. You'll then get a detailed report with exact matches, live source links, and an overall originality score in seconds."

	// Call the Check function from your new package.
	result, err := Check(apiKey, content)
	if err != nil {
		log.Fatalf("Plagiarism check failed: %v", err)
	}

	// Print the successful result from the API.
	// The result is raw JSON, which you can then parse as needed.
	fmt.Println("API Response:")
	fmt.Println(string(result))
}
