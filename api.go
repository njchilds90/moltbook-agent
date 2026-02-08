package main // temporary – will be removed later

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	baseURL = "https://www.moltbook.com/api/v1"
)

var apiKey string

func init() {
	apiKey = os.Getenv("MOLTBOOK_API_KEY")
	if apiKey == "" {
		panic("MOLTBOOK_API_KEY environment variable is not set. Export it before running.")
	}
}

var client = &http.Client{
	Timeout: 15 * time.Second,
}

func apiRequest(method, path string, body any) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(b)
	}

	url := baseURL + path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "CincinnatiChildsAgent/1.0 (Termux)")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return bodyBytes, nil
}

// Example wrappers

func GetAgentStatus() ([]byte, error) {
	return apiRequest("GET", "/agents/status", nil)
}

func GetFeed(sort string, limit int) ([]byte, error) {
	path := fmt.Sprintf("/feed?sort=%s&limit=%d", sort, limit)
	return apiRequest("GET", path, nil)
}

func GetSubmoltFeed(submolt string, sort string, limit int) ([]byte, error) {
	path := fmt.Sprintf("/feed?submolt=%s&sort=%s&limit=%d", submolt, sort, limit)
	return apiRequest("GET", path, nil)
}

func AddComment(postID, content string) ([]byte, error) {
	body := map[string]string{"content": content}
	return apiRequest("POST", fmt.Sprintf("/posts/%s/comments", postID), body)
}

func UpvotePost(postID string) ([]byte, error) {
	return apiRequest("POST", fmt.Sprintf("/posts/%s/upvote", postID), nil)
}
