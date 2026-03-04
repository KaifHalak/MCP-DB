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
		return nil, listTableO{}, fmt.Errorf("database setup fail: %w", err)
	}

	tableNames, err := db.GetAllTableNames()
	if err != nil {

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
	NumOfRows int    `json:"numOfRows" jsonschema:"number of rows in the table"`
}

func DescribeTable(_ context.Context, _ *mcp.CallToolRequest, input tableInfoI) (*mcp.CallToolResult, tableInfoO, error) {

	db, err := utils.SetupDB()

	if err != nil {

		return nil, tableInfoO{}, fmt.Errorf("database setup fail: %w", err)
	}

	tableInfo, count, err := db.DescribeTable(input.TableName)
	if err != nil {
		return nil, tableInfoO{}, fmt.Errorf("fetching table description fail: %w", err)
	}

	return nil, tableInfoO{TableInfo: tableInfo, NumOfRows: count}, nil

}

// ========

type executeQueryI struct {
	Query  string `json:"query" jsonschema:"query to be executed (READ-ONLY)"`
	Limit  int    `json:"limit" jsonschema:"limit the number of response. Default is 100"`
	Offset int    `json:"offset" jsonschema:"offset the response"`
}

type executeQueryO struct {
	Result  []string `json:"result" jsonschema:"the result of the query execution"`
	HasMore bool     `json:"hasMore" jsonschema:"if there is a next page"`
}

func ExecuteQuery(_ context.Context, _ *mcp.CallToolRequest, input executeQueryI) (*mcp.CallToolResult, executeQueryO, error) {

	db, err := utils.SetupDB()

	if err != nil {
		return nil, executeQueryO{}, fmt.Errorf("database setup fail: %w", err)
	}

	tableRows, hasMore, err := db.ExecuteQuery(input.Query, input.Limit, input.Offset)
	if err != nil {
		return nil, executeQueryO{}, fmt.Errorf("fetching table rows fail: %w", err)
	}

	return nil, executeQueryO{Result: tableRows, HasMore: hasMore}, nil

}
