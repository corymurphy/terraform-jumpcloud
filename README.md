# Terraform Provider for JumpCloud

A Terraform provider for managing JumpCloud commands with full CRUD operations.

## Features

- ✅ Create, Read, Update, Delete (CRUD) operations for JumpCloud commands
- ✅ Full test coverage with unit and acceptance tests
- ✅ Minimal third-party dependencies (only Terraform Plugin SDK)
- ✅ Support for all command types (Linux, Mac, Windows)
- ✅ Configurable via environment variables or provider block

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.21
- JumpCloud API Key

## Building the Provider

```bash
# Download dependencies
make deps

# Build the provider
make build

# Install to local Terraform plugins directory
make install
```

## Using the Provider

### Provider Configuration

```hcl
terraform {
  required_providers {
    jumpcloud = {
      source = "registry.terraform.io/example/jumpcloud"
      version = "0.1.0"
    }
  }
}

provider "jumpcloud" {
  api_key = "your-api-key-here"  # Or set JUMPCLOUD_API_KEY env var
  org_id  = "your-org-id"        # Optional, or set JUMPCLOUD_ORG_ID env var
}
```

### Resource: jumpcloud_command

#### Example: Linux Command

```hcl
resource "jumpcloud_command" "update_system" {
  name         = "Update System Packages"
  command      = "apt-get update && apt-get upgrade -y"
  command_type = "linux"
  user         = "root"
  sudo         = true
  timeout      = "300"
  launch_type  = "manual"
}
```

#### Example: Scheduled Command

```hcl
resource "jumpcloud_command" "cleanup" {
  name                 = "Daily Cleanup"
  command              = "/usr/local/bin/cleanup.sh"
  command_type         = "linux"
  user                 = "admin"
  sudo                 = true
  timeout              = "600"
  launch_type          = "scheduled"
  schedule             = "0 2 * * *"  # 2 AM daily
  schedule_repeat_type = "daily"
}
```

#### Example: Command with Files

```hcl
resource "jumpcloud_command" "deploy_script" {
  name         = "Deploy Application"
  command      = "bash /tmp/deploy.sh"
  command_type = "linux"
  user         = "deploy"
  timeout      = "900"
  files        = [
    "deploy.sh",
    "config.json"
  ]
}
```

### Argument Reference

#### Required

- `name` - (String) Name of the command
- `command` - (String) Command to execute
- `command_type` - (String) Type of command: `linux`, `mac`, or `windows`

#### Optional

- `user` - (String) User to run the command as
- `sudo` - (Boolean) Run command with sudo privileges (default: false)
- `shell` - (String) Shell to use for execution
- `timeout` - (String) Command timeout in seconds (default: "120")
- `launch_type` - (String) How to launch: `manual`, `trigger`, or `scheduled` (default: "manual")
- `schedule` - (String) Cron schedule for scheduled commands
- `schedule_repeat_type` - (String) Schedule repeat type
- `trigger` - (String) Trigger condition for triggered commands
- `files` - (List of String) Files associated with the command

### Attributes Reference

- `id` - The ID of the command
- `organization` - Organization ID the command belongs to

## Development

### Running Tests

```bash
# Run unit tests
make test

# Run acceptance tests (requires valid JumpCloud credentials)
export JUMPCLOUD_API_KEY="your-api-key"
make testacc

# Format code
make fmt

# Run linter
make lint

# Run vet
make vet
```

### Test Coverage

The provider includes comprehensive test coverage:

- **Unit Tests**: Mock-based tests for all CRUD operations
- **Schema Tests**: Validation of resource and provider schemas
- **Integration Tests**: HTTP server-based tests for API client
- **Acceptance Tests**: End-to-end tests with actual JumpCloud API

### Project Structure

```
.
├── main.go                    # Provider entry point
├── provider.go                # Provider definition and configuration
├── resource_command.go        # Command resource implementation
├── client.go                  # JumpCloud API client
├── provider_test.go           # Provider tests
├── resource_command_test.go   # Resource tests
├── client_test.go             # Client tests
├── go.mod                     # Go module definition
├── Makefile                   # Build and test automation
└── README.md                  # This file
```

## API Client

The provider includes a custom JumpCloud API client with minimal dependencies:

- Pure Go HTTP client (no external HTTP libraries)
- Automatic header management (API key, org ID)
- JSON marshaling/unmarshaling
- Error handling and HTTP status code validation
- Configurable timeout (30 seconds default)

## Environment Variables

- `JUMPCLOUD_API_KEY` - JumpCloud API key (required)
- `JUMPCLOUD_ORG_ID` - JumpCloud organization ID (optional)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Run `make test` to ensure tests pass
5. Submit a pull request

## License

MIT License - See LICENSE file for details

## Resources

- [JumpCloud API Documentation](https://docs.jumpcloud.com/api/)
- [Terraform Provider Development](https://www.terraform.io/docs/extend/writing-custom-providers.html)
- [JumpCloud Commands](https://docs.jumpcloud.com/1.0/commands)

## Support

For issues and questions:
- Open an issue on GitHub
- Check existing issues for similar problems
- Review JumpCloud API documentation
