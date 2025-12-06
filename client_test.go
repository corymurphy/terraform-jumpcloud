package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewJumpCloudClient(t *testing.T) {
	client := NewJumpCloudClient("test-api-key", "test-org-id")

	if client.APIKey != "test-api-key" {
		t.Errorf("Expected APIKey to be 'test-api-key', got '%s'", client.APIKey)
	}

	if client.OrgID != "test-org-id" {
		t.Errorf("Expected OrgID to be 'test-org-id', got '%s'", client.OrgID)
	}

	if client.HTTPClient == nil {
		t.Error("Expected HTTPClient to be initialized")
	}
}

func TestGetCommand(t *testing.T) {
	expectedCmd := &Command{
		ID:          "test-id-123",
		Name:        "Test Command",
		Command:     "echo 'test'",
		CommandType: "linux",
		User:        "root",
		Sudo:        true,
		Timeout:     "120",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/commands/test-id-123" {
			t.Errorf("Expected path /commands/test-id-123, got %s", r.URL.Path)
		}

		apiKey := r.Header.Get("x-api-key")
		if apiKey != "test-api-key" {
			t.Errorf("Expected x-api-key header to be 'test-api-key', got '%s'", apiKey)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expectedCmd)
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	client.GetCommand("test-id-123")
}

func TestGetCommand_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "Command not found"}`))
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	_, err := client.GetCommand("non-existent-id")
	if err == nil {
		t.Error("Expected error for non-existent command, got nil")
	}
}

func TestGetCommand_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	_, err := client.GetCommand("test-id")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestCreateCommand(t *testing.T) {
	inputCmd := &Command{
		Name:        "New Command",
		Command:     "ls -la",
		CommandType: "linux",
		User:        "admin",
		Sudo:        false,
		Timeout:     "60",
	}

	expectedResponse := &Command{
		ID:          "new-id-456",
		Name:        "New Command",
		Command:     "ls -la",
		CommandType: "linux",
		User:        "admin",
		Sudo:        false,
		Timeout:     "60",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		if r.URL.Path != "/commands" {
			t.Errorf("Expected path /commands, got %s", r.URL.Path)
		}

		var receivedCmd Command
		if err := json.NewDecoder(r.Body).Decode(&receivedCmd); err != nil {
			t.Errorf("Failed to decode request body: %v", err)
		}

		if receivedCmd.Name != inputCmd.Name {
			t.Errorf("Expected name '%s', got '%s'", inputCmd.Name, receivedCmd.Name)
		}

		if receivedCmd.Command != inputCmd.Command {
			t.Errorf("Expected command '%s', got '%s'", inputCmd.Command, receivedCmd.Command)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(expectedResponse)
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	created, err := client.CreateCommand(inputCmd)
	if err != nil {
		t.Fatalf("CreateCommand returned error: %v", err)
	}

	if created.ID != expectedResponse.ID {
		t.Errorf("Expected ID '%s', got '%s'", expectedResponse.ID, created.ID)
	}

	if created.Name != expectedResponse.Name {
		t.Errorf("Expected Name '%s', got '%s'", expectedResponse.Name, created.Name)
	}
}

func TestUpdateCommand(t *testing.T) {
	updateCmd := &Command{
		Name:        "Updated Command",
		Command:     "pwd",
		CommandType: "linux",
		User:        "user1",
		Sudo:        true,
		Timeout:     "90",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("Expected PUT request, got %s", r.Method)
		}

		if r.URL.Path != "/commands/test-id-789" {
			t.Errorf("Expected path /commands/test-id-789, got %s", r.URL.Path)
		}

		var receivedCmd Command
		if err := json.NewDecoder(r.Body).Decode(&receivedCmd); err != nil {
			t.Errorf("Failed to decode request body: %v", err)
		}

		if receivedCmd.Name != updateCmd.Name {
			t.Errorf("Expected name '%s', got '%s'", updateCmd.Name, receivedCmd.Name)
		}

		receivedCmd.ID = "test-id-789"
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(receivedCmd)
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	updated, err := client.UpdateCommand("test-id-789", updateCmd)
	if err != nil {
		t.Fatalf("UpdateCommand returned error: %v", err)
	}

	if updated.ID != "test-id-789" {
		t.Errorf("Expected ID 'test-id-789', got '%s'", updated.ID)
	}

	if updated.Name != updateCmd.Name {
		t.Errorf("Expected Name '%s', got '%s'", updateCmd.Name, updated.Name)
	}
}

func TestDeleteCommand(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE request, got %s", r.Method)
		}

		if r.URL.Path != "/commands/test-id-delete" {
			t.Errorf("Expected path /commands/test-id-delete, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	err := client.DeleteCommand("test-id-delete")
	if err != nil {
		t.Fatalf("DeleteCommand returned error: %v", err)
	}
}

func TestDeleteCommand_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal server error"}`))
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-api-key", "test-org-id", WithBaseURL(server.URL))

	err := client.DeleteCommand("test-id")
	if err == nil {
		t.Error("Expected error for failed delete, got nil")
	}
}

func TestDoRequest_WithOrgID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgID := r.Header.Get("x-org-id")
		if orgID != "org-123" {
			t.Errorf("Expected x-org-id header to be 'org-123', got '%s'", orgID)
		}

		apiKey := r.Header.Get("x-api-key")
		if apiKey != "test-key" {
			t.Errorf("Expected x-api-key header to be 'test-key', got '%s'", apiKey)
		}

		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("Expected Content-Type to be 'application/json', got '%s'", contentType)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-key", "org-123", WithBaseURL(server.URL))

	_, err := client.doRequest("GET", "/test", nil)
	if err != nil {
		t.Fatalf("doRequest returned error: %v", err)
	}
}

func TestDoRequest_WithoutOrgID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgID := r.Header.Get("x-org-id")
		if orgID != "" {
			t.Errorf("Expected x-org-id header to be empty, got '%s'", orgID)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-key", "", WithBaseURL(server.URL))

	_, err := client.doRequest("GET", "/test", nil)
	if err != nil {
		t.Fatalf("doRequest returned error: %v", err)
	}
}

func TestDoRequest_WithRequestBody(t *testing.T) {
	testData := map[string]string{"key": "value"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var received map[string]string
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		if received["key"] != "value" {
			t.Errorf("Expected key 'value', got '%s'", received["key"])
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(received)
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-key", "", WithBaseURL(server.URL))

	respBody, err := client.doRequest("POST", "/test", testData)
	if err != nil {
		t.Fatalf("doRequest returned error: %v", err)
	}

	var response map[string]string
	if err := json.Unmarshal(respBody, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["key"] != "value" {
		t.Errorf("Expected response key 'value', got '%s'", response["key"])
	}
}

func TestCommand_JSONMarshaling(t *testing.T) {
	cmd := &Command{
		ID:          "test-123",
		Name:        "Test",
		Command:     "echo test",
		CommandType: "linux",
		Sudo:        true,
		Files:       []string{"file1.sh", "file2.sh"},
	}

	jsonData, err := json.Marshal(cmd)
	if err != nil {
		t.Fatalf("Failed to marshal command: %v", err)
	}

	var unmarshaled Command
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal command: %v", err)
	}

	if unmarshaled.ID != cmd.ID {
		t.Errorf("Expected ID '%s', got '%s'", cmd.ID, unmarshaled.ID)
	}

	if unmarshaled.Name != cmd.Name {
		t.Errorf("Expected Name '%s', got '%s'", cmd.Name, unmarshaled.Name)
	}

	if len(unmarshaled.Files) != len(cmd.Files) {
		t.Errorf("Expected %d files, got %d", len(cmd.Files), len(unmarshaled.Files))
	}
}

func TestClientOption_WithHTTPClient(t *testing.T) {
	customClient := &http.Client{
		Timeout: 5 * time.Second,
	}

	client := NewJumpCloudClient("test-key", "test-org", WithHTTPClient(customClient))

	if client.HTTPClient != customClient {
		t.Error("Expected custom HTTP client to be used")
	}

	if client.HTTPClient.Timeout != 5*time.Second {
		t.Errorf("Expected timeout to be 5s, got %v", client.HTTPClient.Timeout)
	}
}

func TestClientOption_MultipleOptions(t *testing.T) {
	customURL := "https://custom.example.com"
	customTimeout := 45 * time.Second
	customClient := &http.Client{}

	client := NewJumpCloudClient("test-key", "test-org",
		WithBaseURL(customURL),
		WithTimeout(customTimeout),
		WithHTTPClient(customClient),
	)

	if client.BaseURL != customURL {
		t.Errorf("Expected BaseURL '%s', got '%s'", customURL, client.BaseURL)
	}

	if client.HTTPClient != customClient {
		t.Error("Expected custom HTTP client to be used")
	}

	// Note: WithTimeout is applied before WithHTTPClient, so the custom client wins
	if client.HTTPClient.Timeout != 0 {
		t.Errorf("Expected timeout to be 0 (from custom client), got %v", client.HTTPClient.Timeout)
	}
}

func TestCreateCommand_WithFiles(t *testing.T) {
	inputCmd := &Command{
		Name:        "Command with files",
		Command:     "bash script.sh",
		CommandType: "linux",
		Files:       []string{"file1.sh", "file2.sh", "config.json"},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var receivedCmd Command
		if err := json.NewDecoder(r.Body).Decode(&receivedCmd); err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		if len(receivedCmd.Files) != 3 {
			t.Errorf("Expected 3 files, got %d", len(receivedCmd.Files))
		}

		receivedCmd.ID = "cmd-with-files"
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(receivedCmd)
	}))
	defer server.Close()

	client := NewJumpCloudClient("test-key", "", WithBaseURL(server.URL))

	created, err := client.CreateCommand(inputCmd)
	if err != nil {
		t.Fatalf("CreateCommand returned error: %v", err)
	}

	if len(created.Files) != 3 {
		t.Errorf("Expected 3 files in response, got %d", len(created.Files))
	}
}

func TestCommand_AllFields(t *testing.T) {
	cmd := &Command{
		ID:                 "full-cmd-123",
		Name:               "Full Command",
		Command:            "echo test",
		CommandType:        "linux",
		User:               "testuser",
		Sudo:               true,
		Shell:              "/bin/bash",
		Timeout:            "300",
		LaunchType:         "scheduled",
		Schedule:           "0 * * * *",
		ScheduleRepeatType: "hourly",
		Trigger:            "on_boot",
		Organization:       "org-456",
		Files:              []string{"script.sh"},
	}

	jsonData, err := json.Marshal(cmd)
	if err != nil {
		t.Fatalf("Failed to marshal command: %v", err)
	}

	var unmarshaled Command
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal command: %v", err)
	}

	if unmarshaled.LaunchType != cmd.LaunchType {
		t.Errorf("Expected LaunchType '%s', got '%s'", cmd.LaunchType, unmarshaled.LaunchType)
	}

	if unmarshaled.Schedule != cmd.Schedule {
		t.Errorf("Expected Schedule '%s', got '%s'", cmd.Schedule, unmarshaled.Schedule)
	}

	if unmarshaled.Trigger != cmd.Trigger {
		t.Errorf("Expected Trigger '%s', got '%s'", cmd.Trigger, unmarshaled.Trigger)
	}
}
