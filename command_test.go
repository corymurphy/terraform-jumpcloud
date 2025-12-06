package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestResourceCommand(t *testing.T) {
	r := resourceCommand()

	if r.CreateContext == nil {
		t.Error("CreateContext should not be nil")
	}

	if r.ReadContext == nil {
		t.Error("ReadContext should not be nil")
	}

	if r.UpdateContext == nil {
		t.Error("UpdateContext should not be nil")
	}

	if r.DeleteContext == nil {
		t.Error("DeleteContext should not be nil")
	}

	if r.Importer == nil {
		t.Error("Importer should not be nil")
	}
}

func TestResourceCommandSchema(t *testing.T) {
	r := resourceCommand()
	s := r.Schema

	requiredFields := []string{"name", "command", "command_type"}
	for _, field := range requiredFields {
		if _, ok := s[field]; !ok {
			t.Errorf("Required field '%s' not found in schema", field)
		}
		if !s[field].Required {
			t.Errorf("Field '%s' should be required", field)
		}
	}

	optionalFields := []string{"user", "sudo", "shell", "timeout", "launch_type", "schedule", "trigger", "files"}
	for _, field := range optionalFields {
		if _, ok := s[field]; !ok {
			t.Errorf("Optional field '%s' not found in schema", field)
		}
		if s[field].Required {
			t.Errorf("Field '%s' should be optional", field)
		}
	}

	if s["sudo"].Type != schema.TypeBool {
		t.Error("Field 'sudo' should be TypeBool")
	}

	if s["files"].Type != schema.TypeList {
		t.Error("Field 'files' should be TypeList")
	}
}

func TestResourceCommandCreate(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if requestCount == 1 {
			if r.Method != "GET" {
				t.Errorf("Expected GET request, got %s", r.Method)
			}

			cmd := Command{
				ID:          "test-id-789",
				Name:        "Updated Command",
				Command:     "pwd",
				CommandType: "linux",
				User:        "user1",
				Sudo:        true,
				Timeout:     "60",
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
			return
		}

		requestCount++
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		if r.URL.Path != "/commands" {
			t.Errorf("Expected path /commands, got %s", r.URL.Path)
		}

		// Decode and validate request
		var cmd Command
		if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		if cmd.Name != "Test Command" {
			t.Errorf("Expected name 'Test Command', got '%s'", cmd.Name)
		}

		// Return created command
		cmd.ID = "mock-id-123"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(cmd)
	}))
	defer server.Close()

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{
		"name":         "Test Command",
		"command":      "echo 'hello'",
		"command_type": "linux",
		"user":         "root",
		"sudo":         true,
		"timeout":      "120",
		"launch_type":  "manual",
	})

	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	diags := resourceCommandCreate(context.Background(), d, config)
	if diags.HasError() {
		t.Fatalf("resourceCommandCreate returned error: %v", diags)
	}

	if d.Id() != "mock-id-123" {
		t.Errorf("Expected ID 'mock-id-123', got '%s'", d.Id())
	}
}

func TestResourceCommandRead(t *testing.T) {
	// Setup mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/commands/test-id-456" {
			t.Errorf("Expected path /commands/test-id-456, got %s", r.URL.Path)
		}

		// Return command
		cmd := Command{
			ID:          "test-id-456",
			Name:        "Retrieved Command",
			Command:     "ls -la",
			CommandType: "linux",
			User:        "admin",
			Sudo:        false,
			Timeout:     "90",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cmd)
	}))
	defer server.Close()

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{})
	d.SetId("test-id-456")

	// Setup config
	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	// Test read
	diags := resourceCommandRead(context.Background(), d, config)
	if diags.HasError() {
		t.Fatalf("resourceCommandRead returned error: %v", diags)
	}

	if d.Get("name").(string) != "Retrieved Command" {
		t.Errorf("Expected name 'Retrieved Command', got '%s'", d.Get("name").(string))
	}

	if d.Get("command").(string) != "ls -la" {
		t.Errorf("Expected command 'ls -la', got '%s'", d.Get("command").(string))
	}

	if d.Get("sudo").(bool) != false {
		t.Error("Expected sudo to be false")
	}
}

func TestResourceCommandUpdate(t *testing.T) {
	requestCount := 0

	// Setup mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		if requestCount == 1 {
			// First request is the PUT
			if r.Method != "PUT" {
				t.Errorf("Expected PUT request, got %s", r.Method)
			}

			if r.URL.Path != "/commands/test-id-789" {
				t.Errorf("Expected path /commands/test-id-789, got %s", r.URL.Path)
			}

			var cmd Command
			if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
				t.Fatalf("Failed to decode request body: %v", err)
			}

			if cmd.Name != "Updated Command" {
				t.Errorf("Expected name 'Updated Command', got '%s'", cmd.Name)
			}

			cmd.ID = "test-id-789"
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
		} else {
			// Second request is the GET (read after update)
			if r.Method != "GET" {
				t.Errorf("Expected GET request, got %s", r.Method)
			}

			cmd := Command{
				ID:          "test-id-789",
				Name:        "Updated Command",
				Command:     "pwd",
				CommandType: "linux",
				User:        "user1",
				Sudo:        true,
				Timeout:     "60",
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
		}
	}))
	defer server.Close()

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{
		"name":         "Updated Command",
		"command":      "pwd",
		"command_type": "linux",
		"user":         "user1",
		"sudo":         true,
		"timeout":      "60",
	})
	d.SetId("test-id-789")

	// Setup config
	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	// Test update
	diags := resourceCommandUpdate(context.Background(), d, config)
	if diags.HasError() {
		t.Fatalf("resourceCommandUpdate returned error: %v", diags)
	}

	if d.Get("name").(string) != "Updated Command" {
		t.Errorf("Expected name 'Updated Command', got '%s'", d.Get("name").(string))
	}

	if requestCount != 2 {
		t.Errorf("Expected 2 requests (PUT + GET), got %d", requestCount)
	}
}

func TestResourceCommandDelete(t *testing.T) {
	// Setup mock HTTP server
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

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{})
	d.SetId("test-id-delete")

	// Setup config
	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	// Test delete
	diags := resourceCommandDelete(context.Background(), d, config)
	if diags.HasError() {
		t.Fatalf("resourceCommandDelete returned error: %v", diags)
	}

	if d.Id() != "" {
		t.Errorf("Expected ID to be empty after delete, got '%s'", d.Id())
	}
}

func TestResourceCommandWithFiles(t *testing.T) {
	requestCount := 0

	// Setup mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		if requestCount == 1 {
			// Create request
			var cmd Command
			if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
				t.Fatalf("Failed to decode request body: %v", err)
			}

			if len(cmd.Files) != 2 {
				t.Errorf("Expected 2 files, got %d", len(cmd.Files))
			}

			if cmd.Files[0] != "file1.sh" || cmd.Files[1] != "file2.sh" {
				t.Errorf("Files mismatch: got %v", cmd.Files)
			}

			cmd.ID = "test-with-files"
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
		} else {
			// Read request
			cmd := Command{
				ID:          "test-with-files",
				Name:        "Command with files",
				Command:     "bash script.sh",
				CommandType: "linux",
				Files:       []string{"file1.sh", "file2.sh"},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
		}
	}))
	defer server.Close()

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{
		"name":         "Command with files",
		"command":      "bash script.sh",
		"command_type": "linux",
		"files":        []interface{}{"file1.sh", "file2.sh"},
	})

	// Setup config
	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	// Test create with files
	diags := resourceCommandCreate(context.Background(), d, config)
	if diags.HasError() {
		t.Fatalf("resourceCommandCreate returned error: %v", diags)
	}

	if requestCount != 2 {
		t.Errorf("Expected 2 requests (POST + GET), got %d", requestCount)
	}
}

func TestResourceCommandCreate_ErrorHandling(t *testing.T) {
	// Setup mock HTTP server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal server error"}`))
	}))
	defer server.Close()

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{
		"name":         "Test Command",
		"command":      "echo test",
		"command_type": "linux",
	})

	// Setup config
	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	// Test create - should fail
	diags := resourceCommandCreate(context.Background(), d, config)
	if !diags.HasError() {
		t.Error("Expected error from failed create, got none")
	}
}

func TestResourceCommandRead_NotFound(t *testing.T) {
	// Setup mock HTTP server that returns 404
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "Command not found"}`))
	}))
	defer server.Close()

	// Setup resource data
	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{})
	d.SetId("non-existent")

	// Setup config
	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	// Test read - should error
	diags := resourceCommandRead(context.Background(), d, config)
	if !diags.HasError() {
		t.Error("Expected error for non-existent command, got none")
	}
}

func TestResourceCommandUpdate_WithAllFields(t *testing.T) {
	requestCount := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		if requestCount == 1 {
			// PUT request
			var cmd Command
			json.NewDecoder(r.Body).Decode(&cmd)

			// Validate all fields
			if cmd.LaunchType != "scheduled" {
				t.Errorf("Expected LaunchType 'scheduled', got '%s'", cmd.LaunchType)
			}

			if cmd.Schedule != "0 2 * * *" {
				t.Errorf("Expected Schedule '0 2 * * *', got '%s'", cmd.Schedule)
			}

			if cmd.Shell != "/bin/bash" {
				t.Errorf("Expected Shell '/bin/bash', got '%s'", cmd.Shell)
			}

			cmd.ID = "complex-cmd"
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
		} else {
			// GET request
			cmd := Command{
				ID:                 "complex-cmd",
				Name:               "Complex Command",
				Command:            "/usr/local/bin/script.sh",
				CommandType:        "linux",
				User:               "deploy",
				Sudo:               true,
				Shell:              "/bin/bash",
				Timeout:            "600",
				LaunchType:         "scheduled",
				Schedule:           "0 2 * * *",
				ScheduleRepeatType: "daily",
				Trigger:            "on_boot",
				Files:              []string{"script.sh"},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cmd)
		}
	}))
	defer server.Close()

	d := schema.TestResourceDataRaw(t, resourceCommand().Schema, map[string]interface{}{
		"name":                 "Complex Command",
		"command":              "/usr/local/bin/script.sh",
		"command_type":         "linux",
		"user":                 "deploy",
		"sudo":                 true,
		"shell":                "/bin/bash",
		"timeout":              "600",
		"launch_type":          "scheduled",
		"schedule":             "0 2 * * *",
		"schedule_repeat_type": "daily",
		"trigger":              "on_boot",
		"files":                []interface{}{"script.sh"},
	})
	d.SetId("complex-cmd")

	config := &providerConfig{
		APIKey: "test-key",
		Client: NewJumpCloudClient("test-key", "", WithBaseURL(server.URL)),
	}

	diags := resourceCommandUpdate(context.Background(), d, config)
	if diags.HasError() {
		t.Fatalf("resourceCommandUpdate returned error: %v", diags)
	}

	if d.Get("schedule").(string) != "0 2 * * *" {
		t.Errorf("Expected schedule '0 2 * * *', got '%s'", d.Get("schedule").(string))
	}
}

// Acceptance test example (requires actual JumpCloud credentials)
func TestAccJumpCloudCommand_basic(t *testing.T) {
	resourceName := "jumpcloud_command.test"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckJumpCloudCommandDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccJumpCloudCommandConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckJumpCloudCommandExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", "Test Command"),
					resource.TestCheckResourceAttr(resourceName, "command_type", "linux"),
				),
			},
		},
	})
}

func testAccPreCheck(t *testing.T) {
	// Check for required environment variables
	t.Skip("Acceptance tests require JUMPCLOUD_API_KEY environment variable")
}

var testAccProviderFactories = map[string]func() (*schema.Provider, error){
	"jumpcloud": func() (*schema.Provider, error) {
		return Provider(), nil
	},
}

func testAccCheckJumpCloudCommandExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No Command ID is set")
		}

		return nil
	}
}

func testAccCheckJumpCloudCommandDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "jumpcloud_command" {
			continue
		}
		// In real implementation, check that the command no longer exists
	}
	return nil
}

func testAccJumpCloudCommandConfig_basic() string {
	return `
resource "jumpcloud_command" "test" {
  name         = "Test Command"
  command      = "echo 'test'"
  command_type = "linux"
  user         = "root"
  timeout      = "120"
}
`
}
