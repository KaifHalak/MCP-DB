package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	dbTools "MCP-DB/server/tools"
)

func main() {

	// MCP server.
	// nil -> For now its a simple server, no extra capabilties
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{Name: "list-table", Description: "Get all table names in the database"}, dbTools.ListTable)

	mcp.AddTool(server, &mcp.Tool{Name: "describe-table", Description: "Get information on a table"}, dbTools.DescribeTable)

	mcp.AddTool(server, &mcp.Tool{Name: "execute-query", Description: "Execute query to view dynamic data (READ-ONLY)"}, dbTools.ExecuteQuery)

	// Run the server over stdin/stdout, until the client disconnects.
	err := server.Run(context.Background(), &mcp.StdioTransport{})
	if err != nil {
		log.Fatal(err)
	}
}
