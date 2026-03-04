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

// ========

type tableInfoI struct {
	TableName string `json:"tableName" jsonschema:"information about a table"`
}

type tableInfoO struct {
	TableInfo string `json:"tableInfo" jsonschema:"information about a table"`
}

func DescribeTable(_ context.Context, _ *mcp.CallToolRequest, input tableInfoI) (*mcp.CallToolResult, tableInfoO, error) {

	db, err := utils.SetupDB()

	if err != nil {
		fmt.Print(err)
		return nil, tableInfoO{}, fmt.Errorf("database setup fail: %w", err)
	}

	tableInfo, err := db.DescribeTable(input.TableName)
	if err != nil {
		fmt.Print(err)
		return nil, tableInfoO{}, fmt.Errorf("fetching table description fail: %w", err)
	}

	return nil, tableInfoO{TableInfo: tableInfo}, nil

}

// ========

type executeQueryI struct {
	Query string `json:"query" jsonschema:"query to be executed (READ-ONLY)"`
}

type executeQueryO struct {
	Result []string `json:"query" jsonschema:"the result of the query execution"`
}

func ExecuteQuery(_ context.Context, _ *mcp.CallToolRequest, input executeQueryI) (*mcp.CallToolResult, executeQueryO, error) {

	db, err := utils.SetupDB()

	if err != nil {
		return nil, executeQueryO{}, fmt.Errorf("database setup fail: %w", err)
	}

	tableRows, err := db.ExecuteQuery(input.Query)
	if err != nil {
		return nil, executeQueryO{}, fmt.Errorf("fetching table rows fail: %w", err)
	}

	return nil, executeQueryO{Result: tableRows}, nil

}
