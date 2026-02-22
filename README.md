# cosmos-cli

[![CI](https://github.com/backpaper0/cosmos-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/backpaper0/cosmos-cli/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.23-blue)](https://go.dev)

A single-binary CLI tool for managing Azure Cosmos DB NoSQL API resources — databases, containers, documents, and queries — directly from your terminal.

## Features

- **Database management** — list, create, and delete databases
- **Container management** — list, create, describe, and delete containers with partition key configuration
- **Document operations** — get, create, upsert, and delete items; supports inline JSON or `@file.json` syntax
- **SQL queries** — execute SQL queries against any container; load query from a file with `--query-file`
- **Multiple auth methods** — account key, Azure AD (DefaultAzureCredential), or Cosmos DB Emulator
- **Context management** — save and switch between multiple connection profiles (similar to `kubectl config`)
- **Flexible output formats** — `pretty`, `json`, `table`, and `yaml`

## Installation

### go install (recommended)

```bash
go install github.com/cosmos-cli/cosmos-cli/cmd/cosmos@latest
```

### Download binary (GitHub Releases)

Download the latest binary for your platform from the [Releases page](https://github.com/cosmos-cli/cosmos-cli/releases).

```bash
# Example for Linux (amd64)
curl -L https://github.com/cosmos-cli/cosmos-cli/releases/latest/download/cosmos-linux-amd64 -o cosmos
chmod +x cosmos
sudo mv cosmos /usr/local/bin/
```

### Build from source

```bash
git clone https://github.com/cosmos-cli/cosmos-cli.git
cd cosmos-cli
mise run build
# Binary: ./bin/cosmos
```

## Quick Start

### Authentication setup

Save a connection profile (context) for reuse:

```bash
# With account key
cosmos config set-context mydb \
  --endpoint https://myaccount.documents.azure.com:443 \
  --key YOUR_ACCOUNT_KEY

# With Azure AD (DefaultAzureCredential)
cosmos config set-context mydb \
  --endpoint https://myaccount.documents.azure.com:443 \
  --auth-type aad

# Switch active context
cosmos config use-context mydb
```

### Basic command examples

```bash
# List databases
cosmos database list

# Create a database
cosmos database create mydb

# List containers
cosmos container list --database mydb

# Create a container
cosmos container create \
  --database mydb \
  --name mycontainer \
  --partition-key /userId

# Get a document
cosmos item get \
  --database mydb \
  --container mycontainer \
  --id doc1 \
  --partition-key user123

# Run a SQL query
cosmos query \
  --database mydb \
  --container mycontainer \
  --query "SELECT * FROM c WHERE c.active = true"
```

## Command Reference

### cosmos config

Manage connection contexts (saved connection profiles).

| Subcommand | Description |
|---|---|
| `set-context <name>` | Save a connection profile |
| `use-context <name>` | Switch the active context |
| `get-contexts` | List all saved contexts |

```bash
# Save a context with a key
cosmos config set-context prod \
  --endpoint https://myaccount.documents.azure.com:443 \
  --key YOUR_KEY

# Save a context with Azure AD auth
cosmos config set-context staging \
  --endpoint https://staging.documents.azure.com:443 \
  --auth-type aad

# Switch active context
cosmos config use-context prod

# List all contexts (* = active)
cosmos config get-contexts
```

### cosmos database

| Subcommand | Description |
|---|---|
| `list` | List all databases |
| `create <name>` | Create a database |
| `delete <name>` | Delete a database (prompts for confirmation) |

```bash
cosmos database list
cosmos database create mydb
cosmos database create mydb --throughput 400
cosmos database delete mydb
cosmos database delete mydb --yes   # skip confirmation
```

### cosmos container

| Subcommand | Description |
|---|---|
| `list` | List containers in a database |
| `create` | Create a container |
| `describe` | Show container details (partition key, index policy, throughput) |
| `delete` | Delete a container (prompts for confirmation) |

```bash
cosmos container list --database mydb

cosmos container create \
  --database mydb \
  --name mycontainer \
  --partition-key /userId \
  --throughput 400

cosmos container describe \
  --database mydb \
  --name mycontainer

cosmos container delete \
  --database mydb \
  --name mycontainer
```

### cosmos item

| Subcommand | Description |
|---|---|
| `get` | Retrieve a single document by ID and partition key |
| `create` | Create a new document |
| `upsert` | Insert or replace a document |
| `delete` | Delete a document by ID and partition key |

```bash
# Get a document
cosmos item get \
  --database mydb --container mycontainer \
  --id doc1 --partition-key user123

# Create from inline JSON (with explicit partition key)
cosmos item create \
  --database mydb --container mycontainer \
  --partition-key user123 \
  --body '{"id":"doc1","userId":"user123","name":"Alice"}'

# Create from a file
cosmos item create \
  --database mydb --container mycontainer \
  --partition-key user123 \
  --body @document.json

# Upsert (insert or replace)
cosmos item upsert \
  --database mydb --container mycontainer \
  --partition-key user123 \
  --body @document.json

# Delete a document
cosmos item delete \
  --database mydb --container mycontainer \
  --id doc1 --partition-key user123
```

### cosmos query

Execute a SQL query against a container.

```bash
# Inline query
cosmos query \
  --database mydb \
  --container mycontainer \
  --query "SELECT c.id, c.name FROM c WHERE c.active = true"

# Query from a file
cosmos query \
  --database mydb \
  --container mycontainer \
  --query-file ./queries/active-users.sql

# Output as JSON array
cosmos query \
  --database mydb \
  --container mycontainer \
  --query "SELECT * FROM c" \
  --output json
```

## Global Flags

These flags are available on every command:

| Flag | Default | Description |
|---|---|---|
| `--endpoint` | — | Azure Cosmos DB endpoint URL |
| `--key` | — | Azure Cosmos DB account key |
| `--output` | `pretty` | Output format: `pretty`, `json`, `table`, `yaml` |
| `--context` | — | Name of the context to use for this invocation |
| `--insecure` | `false` | Skip TLS verification (for Windows Emulator with self-signed cert) |

## Authentication

Authentication is resolved in the following priority order:

1. **CLI flags** — `--endpoint` and `--key` passed directly to the command
2. **Environment variables** — `COSMOS_ENDPOINT` and `COSMOS_KEY`
3. **Active context** — the context set by `cosmos config use-context`
4. **DefaultAzureCredential** — falls back to Azure AD authentication (Managed Identity, Azure CLI, etc.)

### Using environment variables

```bash
export COSMOS_ENDPOINT=https://myaccount.documents.azure.com:443
export COSMOS_KEY=YOUR_ACCOUNT_KEY

cosmos database list
```

### Azure Cosmos DB Emulator

The Linux emulator (`mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator:vnext-preview`) uses plain HTTP on port 8081, so no TLS flags are needed:

```bash
cosmos database list \
  --endpoint http://localhost:8081 \
  --key C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw==
```

## Output Formats

Control the output format with the `--output` flag:

| Format | Description |
|---|---|
| `pretty` | Human-readable formatted output (default) |
| `json` | Raw JSON — suitable for piping to `jq` |
| `table` | Tabular format |
| `yaml` | YAML format |

```bash
# Pretty (default)
cosmos database list

# JSON — pipe to jq
cosmos database list --output json | jq '.[].id'

# Table
cosmos container list --database mydb --output table

# YAML
cosmos item get --database mydb --container mycontainer \
  --id doc1 --partition-key user123 --output yaml
```

## Context Management

Contexts let you save and switch between multiple Cosmos DB connection profiles, similar to `kubectl config`.

The configuration file is stored at:
- **Linux/macOS:** `~/.config/cosmos/config.yaml`
- **Windows:** `%APPDATA%\cosmos\config.yaml`

```bash
# Save contexts for different environments
cosmos config set-context dev \
  --endpoint https://dev.documents.azure.com:443 --key DEV_KEY

cosmos config set-context prod \
  --endpoint https://prod.documents.azure.com:443 --auth-type aad

# Switch active context
cosmos config use-context prod

# List all contexts (* marks the active one)
cosmos config get-contexts
#   NAME                 ENDPOINT                                           AUTH-TYPE
# * prod                 https://prod.documents.azure.com:443               aad
#   dev                  https://dev.documents.azure.com:443                key

# Use a specific context for a single command
cosmos database list --context dev
```

## Development

This project is developed with [Claude Code](https://claude.ai/code) and [cc-sdd](https://github.com/gotalab/cc-sdd), a Spec-Driven Development (SDD) workflow for AI-assisted development.

- **Claude Code** — Anthropic's CLI-based AI coding assistant, used for implementation, refactoring, and code review
- **cc-sdd** — A Kiro-style spec-driven development framework that structures AI-assisted development through Requirements → Design → Tasks → Implementation phases

This project uses [mise](https://mise.jdx.dev/) for task management.

### Build, Test, Lint

```bash
# Build
mise run build

# Run tests
mise run test

# Lint
mise run lint
```

### Integration Tests

Integration tests run against a real Cosmos DB endpoint using the official emulator.
They are located in `internal/client/integration_test.go` and are automatically skipped
when the emulator is not running, so they never break CI.

#### Prerequisites

[Docker Desktop](https://www.docker.com/products/docker-desktop/) or Docker Engine is required to run the emulator.

#### Start the Cosmos DB Emulator

```bash
docker run \
  -p 8081:8081 \          # Cosmos DB endpoint port
  -p 1234:1234 \          # Data Explorer port
  --name cosmos-emulator \ # container name (optional)
  -d \                     # run in background
  mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator:vnext-preview
```

Wait about 30–60 seconds for the emulator to finish initializing.

#### Run integration tests

```bash
# Run all tests (unit + integration)
mise run test

# Run only the integration tests
go test ./internal/client/... -v
```

If the emulator is not running, all integration tests are automatically skipped
(via `SkipIfNoEmulator`). No manual tagging or build flags are needed.

#### Emulator connection details

| Field | Value |
|---|---|
| Endpoint | `http://localhost:8081` |
| Master Key | `C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw==` |

These are the well-known, publicly documented default credentials for the Cosmos DB Emulator.

Register the emulator as a named context for easy reuse:

```bash
cosmos config set-context emulator \
  --endpoint http://localhost:8081 \
  --key C2y6yDjf5/R+ob0N8A7Cgv30VRDJIWEHLM+4QDU5DE2nQ9nDuVTqobD4b8mGGyPMbIZnqyMsEcaGQy67XIw/Jw==

cosmos config use-context emulator

# Now all commands target the local emulator
cosmos database list
```

## License

MIT
