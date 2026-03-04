# MCP-DB

A Model Context Protocol (MCP) server written in Go that exposes a SQLite database to AI agents. It allows LLMs to inspect and query a local SQLite database in a **read-only** manner via three structured tools.

## Features

- **List tables** — discover all user-defined tables in the database
- **Describe table** — retrieve the schema and row count of any table
- **Execute query** — run a `SELECT` query with pagination support
- **Read-only enforcement** — `DELETE`, `DROP`, `TRUNCATE`, `UPDATE`, `INSERT`, and `ALTER` are blocked at the application level
- **Stdio transport** — communicates over `stdin/stdout`, compatible with any MCP-compliant client (e.g. Claude Desktop, VS Code Copilot)

## Project Structure

```
.
├── client/
│   └── main.go          # Test client that connects to the server and calls a tool
├── server/
│   ├── main.go          # MCP server entry point; registers tools
│   ├── tools/
│   │   └── dbTools.go   # Tool handlers (ListTable, DescribeTable, ExecuteQuery)
│   └── utils/
│       └── database.go  # SQLite connection and query logic
├── go.mod
└── .env                 # Local config (not committed — see setup below)
```

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- A SQLite database file

## Setup

### 1. Clone the repository

```bash
git clone https://github.com/your-username/MCP-DB.git
cd MCP-DB
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment

Create a `.env` file in the project root:

```env
# Path to your SQLite database file
SQLITE_PATH=./your-database.db

# Absolute path to the compiled server binary (used by the test client)
SERVER_PATH=./server/server.exe
```

> `.env` is not committed to version control. Never commit secrets or local paths.

## Build

### Build the server

```bash
go build -o server/server.exe ./server
```

### Build the test client

```bash
go build -o client/client.exe ./client
```

## Running

### As an MCP server (stdio)

The server communicates over `stdin/stdout`. You do not run it directly. Instead, register it with your MCP client.

**Example: Claude Desktop (`claude_desktop_config.json`)**

```json
{
  "mcpServers": {
    "mcp-db": {
      "command": "C:/path/to/MCP-DB/server/server.exe"
    }
  }
}
```

**Example: VS Code (`.vscode/mcp.json`)**

```json
{
  "servers": {
    "mcp-db": {
      "type": "stdio",
      "command": "C:/path/to/MCP-DB/server/server.exe"
    }
  }
}
```

### Run the test client

The `client/` directory contains a minimal Go client to verify the server works:

```bash
go run ./client
```

This connects to the server binary, calls `execute-query` with `SELECT * FROM users`, and prints the result.

## Available Tools

| Tool             | Description                              | Input                                        |
| ---------------- | ---------------------------------------- | -------------------------------------------- |
| `list-table`     | Returns all table names in the database  | _(none)_                                     |
| `describe-table` | Returns schema and row count for a table | `tableName: string`                          |
| `execute-query`  | Executes a read-only SQL query           | `query: string`, `limit: int`, `offset: int` |
