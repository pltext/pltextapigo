package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// requestPayload defines the structure for the JSON body sent to the API.
type requestPayload struct {
	Content string `json:"content"`
}

// Check sends content to the Pltext API for a plagiarism check.
// It requires an API key for authentication and the text content to be checked.
// It returns the raw response body from the API or an error if one occurs.
func Check(apiKey, content string) ([]byte, error) {
	// The API endpoint URL.
	const apiURL = "http://localhost:5033/api/v1/check"

	// 1. Prepare the JSON payload.
	payload := requestPayload{Content: content}
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal json payload: %w", err)
	}

	// 2. Create a new HTTP POST request.
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}

	// 3. Set the required headers.
	// The API key is sent in the 'X-API-Key' header for security.
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	// 4. Execute the request.
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute http request: %w", err)
	}
	defer resp.Body.Close()

	// 5. Read the response body.
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// 6. Check for non-successful status codes.
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api returned a non-200 status code %d: %s", resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}
