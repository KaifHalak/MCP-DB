package dbTools

import (
	"MCP-DB/server/utils"
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listTableO struct {
	Tables []string `json:"tables" jsonschema:"to fetch table names from the database"`
}

func ListTable(_ context.Context, _ *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, listTableO, error) {

	db, err := utils.SetupDB()

	if err != nil {
		fmt.Print(err)
		return nil, listTableO{}, fmt.Errorf("database setup fail: %w", err)
	}

	tableNames, err := db.GetAllTableNames()
	if err != nil {
		fmt.Print(err)
		return nil, listTableO{}, fmt.Errorf("fetching table names fail: %w", err)
	}

	return nil, listTableO{Tables: tableNames}, nil

}
