package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://console.jumpcloud.com/api"
	defaultTimeout = 30 * time.Second
)

// JumpCloudClient handles API requests to JumpCloud
type JumpCloudClient struct {
	APIKey     string
	OrgID      string
	BaseURL    string
	HTTPClient *http.Client
}

type Client interface {
	CreateCommand(cmd *Command) (*Command, error)
	DeleteCommand(id string) error
	GetCommand(id string) (*Command, error)
	UpdateCommand(id string, cmd *Command) (*Command, error)
}

// ClientOption is a function that configures a JumpCloudClient
type ClientOption func(*JumpCloudClient)

// WithBaseURL sets a custom base URL for the client
func WithBaseURL(baseURL string) ClientOption {
	return func(c *JumpCloudClient) {
		c.BaseURL = baseURL
	}
}

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *JumpCloudClient) {
		c.HTTPClient = client
	}
}

// WithTimeout sets a custom timeout for the HTTP client
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *JumpCloudClient) {
		c.HTTPClient.Timeout = timeout
	}
}

// Command represents a JumpCloud command
type Command struct {
	ID                 string   `json:"_id,omitempty"`
	Name               string   `json:"name"`
	Command            string   `json:"command"`
	CommandType        string   `json:"commandType"`
	User               string   `json:"user,omitempty"`
	Sudo               bool     `json:"sudo,omitempty"`
	Shell              string   `json:"shell,omitempty"`
	Timeout            string   `json:"timeout,omitempty"`
	LaunchType         string   `json:"launchType,omitempty"`
	Schedule           string   `json:"schedule,omitempty"`
	ScheduleRepeatType string   `json:"scheduleRepeatType,omitempty"`
	Trigger            string   `json:"trigger,omitempty"`
	Organization       string   `json:"organization,omitempty"`
	Files              []string `json:"files,omitempty"`
}

// NewJumpCloudClient creates a new JumpCloud API client with options
func NewJumpCloudClient(apiKey, orgID string, opts ...ClientOption) *JumpCloudClient {
	client := &JumpCloudClient{
		APIKey:  apiKey,
		OrgID:   orgID,
		BaseURL: defaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}

	// Apply all options
	for _, opt := range opts {
		opt(client)
	}

	return client
}

// doRequest performs an HTTP request with proper headers
func (c *JumpCloudClient) doRequest(method, path string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.OrgID != "" {
		req.Header.Set("x-org-id", c.OrgID)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// GetCommand retrieves a command by ID
func (c *JumpCloudClient) GetCommand(id string) (*Command, error) {
	respBody, err := c.doRequest("GET", "/commands/"+id, nil)
	if err != nil {
		return nil, err
	}

	var cmd Command
	if err := json.Unmarshal(respBody, &cmd); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &cmd, nil
}

// CreateCommand creates a new command
func (c *JumpCloudClient) CreateCommand(cmd *Command) (*Command, error) {
	respBody, err := c.doRequest("POST", "/commands", cmd)
	if err != nil {
		return nil, err
	}

	var created Command
	if err := json.Unmarshal(respBody, &created); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &created, nil
}

// UpdateCommand updates an existing command
func (c *JumpCloudClient) UpdateCommand(id string, cmd *Command) (*Command, error) {
	respBody, err := c.doRequest("PUT", "/commands/"+id, cmd)
	if err != nil {
		return nil, err
	}

	var updated Command
	if err := json.Unmarshal(respBody, &updated); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &updated, nil
}

// DeleteCommand deletes a command
func (c *JumpCloudClient) DeleteCommand(id string) error {
	_, err := c.doRequest("DELETE", "/commands/"+id, nil)
	return err
}
