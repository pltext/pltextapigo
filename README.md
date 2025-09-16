# Go Pltext SDK

A simple Go SDK for the Pltext plagiarism detection API. This package allows you to easily integrate plagiarism checking functionality into your Go applications.

## Features

- Simple and lightweight Go implementation
- Automatic environment variable loading from `.env` files
- Proper error handling and HTTP status code checking
- Clean JSON payload structure
- Support for local and remote API endpoints

## Installation

### Prerequisites

- Go 1.18 or higher
- Access to a Pltext API server (local or remote)

### Clone the Repository

```bash
git clone <repository-url>
cd go-pltext
```

### Install Dependencies

```bash
go mod tidy
```

## Configuration

### 1. Set up your API Key

Create a `.env` file in the project root:

```bash
# .env
PLTEXT_API_KEY=your_api_key_here
```

**Example:**
```bash
PLTEXT_API_KEY=pltext_82b5b678386ecbfe9a832bae1a09750696bb42ce08abbe18ecdb8ea7d0b9444d
```

### 2. Configure API Endpoint

The default endpoint is set to `http://localhost:5033/api/v1/check`. If you need to use a different endpoint, modify the `apiURL` constant in `pltext.go`:

```go
const apiURL = "http://your-api-server.com/api/v1/check"
```

## Usage

### Basic Usage

```bash
go run main.go pltext.go
```

Or build and run:

```bash
go build
./go-pltext
```

### Using as a Package

You can also use the `Check` function directly in your own Go code:

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    apiKey := "your_api_key_here"
    content := "Your text content to check for plagiarism"
    
    result, err := Check(apiKey, content)
    if err != nil {
        log.Fatalf("Plagiarism check failed: %v", err)
    }
    
    fmt.Println("API Response:")
    fmt.Println(string(result))
}
```

## API Reference

### `Check(apiKey, content string) ([]byte, error)`

Sends content to the Pltext API for plagiarism checking.

**Parameters:**
- `apiKey` (string): Your Pltext API key
- `content` (string): The text content to check for plagiarism

**Returns:**
- `[]byte`: Raw JSON response from the API
- `error`: Error if the request fails

**Example Response:**
```json
{
  "originality_score": 85.5,
  "matches": [
    {
      "source": "example.com",
      "similarity": 15.2,
      "matched_text": "sample matched text"
    }
  ],
  "total_words": 42,
  "checked_words": 42
}
```

## Testing with cURL

You can test the API directly using cURL:

```bash
curl --location 'http://localhost:5033/api/v1/check' \
--header 'X-API-Key: your_api_key_here' \
--header 'Content-Type: application/json' \
--data '{
  "content": "Your text content to check for plagiarism"
}'
```

## Project Structure

```
go-pltext/
├── main.go          # Main application entry point
├── pltext.go        # Core API client functionality
├── go.mod           # Go module definition
├── .env             # Environment variables (not in git)
├── .gitignore       # Git ignore rules
└── README.md        # This file
```

## Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `PLTEXT_API_KEY` | Your Pltext API key | Yes | - |

## Error Handling

The package includes comprehensive error handling for:

- JSON marshaling errors
- HTTP request creation errors
- Network connectivity issues
- Non-200 HTTP status codes
- Response body reading errors

## Security Best Practices

- ✅ API keys are loaded from environment variables
- ✅ `.env` file is excluded from version control
- ✅ No hardcoded credentials in source code
- ✅ Proper error messages without exposing sensitive data

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support and questions:
- Create an issue in the repository
- Check the API documentation
- Ensure your API key is valid and the server is running

## Changelog

### v1.0.0
- Initial release
- Basic plagiarism checking functionality
- Environment variable support
- Local API server support