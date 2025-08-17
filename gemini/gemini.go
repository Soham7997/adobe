package gemini

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
)

// Structs for Gemini API Request
type Part struct {
	Text string `json:"text"`
}

type Content struct {
	Role  string `json:"role"`
	Parts []Part `json:"parts"`
}

type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

// Structs for Gemini API Response
type Candidate struct {
	Content Content `json:"content"`
}

type GeminiResponse struct {
	Candidates []Candidate `json:"candidates"`
}

// Client holds the API key and HTTP client
type Client struct {
	APIKey     string
	HTTPClient *http.Client
}

// NewClient creates a new Gemini client
func NewClient() (*Client, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, errors.New("GEMINI_API_KEY environment variable not set")
	}

	return &Client{
		APIKey:     apiKey,
		HTTPClient: http.DefaultClient,
	}, nil
}

// GenerateContent sends the content to the Gemini API and gets the response
func (c *Client) GenerateContent(contents []Content) (string, error) {
	// Using gemini-1.5-flash as it's fast and efficient for this task
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent?key=%s", c.APIKey)

	reqBody := GeminiRequest{
		Contents: contents,
	}

	payloadBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("error marshalling gemini request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("error creating http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request to gemini: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorBody)
		return "", fmt.Errorf("gemini api returned non-200 status: %d %v", resp.StatusCode, errorBody)
	}

	var geminiRes GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiRes); err != nil {
		return "", fmt.Errorf("error decoding gemini response: %w", err)
	}

	// Safely extract the text
	if len(geminiRes.Candidates) > 0 && len(geminiRes.Candidates[0].Content.Parts) > 0 {
		return geminiRes.Candidates[0].Content.Parts[0].Text, nil
	}

	return "", errors.New("no content generated in gemini response")
}