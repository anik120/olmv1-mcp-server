package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/tools"
	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/types"
	"github.com/sirupsen/logrus"
)

type MCPStdioServer struct {
	server        *types.MCPServer
	ceTools       *tools.ClusterExtensionTools
	catalogTools  *tools.ClusterCatalogTools
	migrationTools *tools.MigrationTools
	logger        *logrus.Logger
}

func NewMCPStdioServer(server *types.MCPServer) *MCPStdioServer {
	return &MCPStdioServer{
		server:        server,
		ceTools:       tools.NewClusterExtensionTools(server),
		catalogTools:  tools.NewClusterCatalogTools(server),
		migrationTools: tools.NewMigrationTools(server),
		logger:        logrus.New(),
	}
}

func (s *MCPStdioServer) Start() error {
	s.logger.Info("Starting MCP stdio server for OLM v1")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}

		var req types.MCPRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.sendError(nil, -32700, "Parse error", err.Error())
			continue
		}

		response := s.handleRequest(context.Background(), req)

		responseBytes, err := json.Marshal(response)
		if err != nil {
			s.sendError(req.ID, -32603, "Internal error", err.Error())
			continue
		}

		fmt.Println(string(responseBytes))
	}

	return scanner.Err()
}

func (s *MCPStdioServer) handleRequest(ctx context.Context, req types.MCPRequest) *types.MCPResponse {
	s.logger.Infof("Handling MCP request: %s", req.Method)

	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "tools/list":
		return s.handleToolsList(req)
	case "tools/call":
		return s.handleToolCall(ctx, req)
	default:
		return &types.MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &types.MCPError{
				Code:    -32601,
				Message: "Method not found",
			},
		}
	}
}

func (s *MCPStdioServer) handleInitialize(req types.MCPRequest) *types.MCPResponse {
	return &types.MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"protocolVersion": "2025-06-18",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "olmv1-mcp-server",
				"version": "1.0.0",
			},
		},
	}
}

func (s *MCPStdioServer) handleToolsList(req types.MCPRequest) *types.MCPResponse {
	tools := []types.MCPTool{
		// ClusterExtension tools
		{
			Name:        "list_cluster_extensions",
			Description: "List ClusterExtensions",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_cluster_extension",
			Description: "Get detailed information about a specific ClusterExtension",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the ClusterExtension",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "create_cluster_extension",
			Description: "Create a new ClusterExtension",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the ClusterExtension",
					},
					"namespace": map[string]interface{}{
						"type":        "string",
						"description": "Target namespace for the extension",
					},
					"packageName": map[string]interface{}{
						"type":        "string",
						"description": "Package name from the catalog",
					},
					"serviceAccount": map[string]interface{}{
						"type":        "string",
						"description": "Service account for the extension",
					},
					"channel": map[string]interface{}{
						"type":        "string",
						"description": "Package channel (optional)",
					},
					"version": map[string]interface{}{
						"type":        "string",
						"description": "Package version (optional)",
					},
					"catalog": map[string]interface{}{
						"type":        "string",
						"description": "Catalog name (optional)",
					},
				},
				"required": []string{"name", "namespace", "packageName", "serviceAccount"},
			},
		},
		{
			Name:        "update_cluster_extension",
			Description: "Update a ClusterExtension",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the ClusterExtension",
					},
					"channel": map[string]interface{}{
						"type":        "string",
						"description": "New channel (optional)",
					},
					"version": map[string]interface{}{
						"type":        "string",
						"description": "New version (optional)",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "delete_cluster_extension",
			Description: "Delete a ClusterExtension",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the ClusterExtension",
					},
				},
				"required": []string{"name"},
			},
		},
		// ClusterCatalog tools
		{
			Name:        "list_cluster_catalogs",
			Description: "List ClusterCatalogs",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_cluster_catalog",
			Description: "Get detailed information about a specific ClusterCatalog",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the ClusterCatalog",
					},
				},
				"required": []string{"name"},
			},
		},
		// Migration tools
		{
			Name:        "plan_migration",
			Description: "Plan migration from OLM v0 to v1 (Subscriptions to ClusterExtensions)",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"namespace": map[string]interface{}{
						"type":        "string",
						"description": "Kubernetes namespace to migrate (default: default)",
					},
				},
			},
		},
		{
			Name:        "validate_migration",
			Description: "Validate migration readiness from OLM v0 to v1",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"namespace": map[string]interface{}{
						"type":        "string",
						"description": "Kubernetes namespace to validate (default: default)",
					},
				},
			},
		},
		{
			Name:        "execute_migration",
			Description: "Execute migration from OLM v0 to v1 (converts Subscriptions to ClusterExtensions)",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"namespace": map[string]interface{}{
						"type":        "string",
						"description": "Kubernetes namespace to migrate (default: default)",
					},
					"dryRun": map[string]interface{}{
						"type":        "string",
						"description": "Set to 'true' for dry run mode (default: false)",
					},
				},
			},
		},
	}

	return &types.MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"tools": tools,
		},
	}
}

func (s *MCPStdioServer) handleToolCall(ctx context.Context, req types.MCPRequest) *types.MCPResponse {
	params, ok := req.Params["arguments"].(map[string]interface{})
	if !ok {
		return &types.MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &types.MCPError{
				Code:    -32602,
				Message: "Invalid params",
			},
		}
	}

	toolName, ok := req.Params["name"].(string)
	if !ok {
		return &types.MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &types.MCPError{
				Code:    -32602,
				Message: "Tool name required",
			},
		}
	}

	// Convert params to string map for existing tool functions
	stringParams := make(map[string]string)
	for k, v := range params {
		if str, ok := v.(string); ok {
			stringParams[k] = str
		}
	}

	var result *types.MCPToolResult
	var err error

	switch toolName {
	// ClusterExtension tools
	case "list_cluster_extensions":
		result, err = s.ceTools.ListClusterExtensions(ctx, stringParams)
	case "get_cluster_extension":
		result, err = s.ceTools.GetClusterExtension(ctx, stringParams)
	case "create_cluster_extension":
		result, err = s.ceTools.CreateClusterExtension(ctx, stringParams)
	case "update_cluster_extension":
		result, err = s.ceTools.UpdateClusterExtension(ctx, stringParams)
	case "delete_cluster_extension":
		result, err = s.ceTools.DeleteClusterExtension(ctx, stringParams)
	// ClusterCatalog tools
	case "list_cluster_catalogs":
		result, err = s.catalogTools.ListClusterCatalogs(ctx, stringParams)
	case "get_cluster_catalog":
		result, err = s.catalogTools.GetClusterCatalog(ctx, stringParams)
	// Migration tools
	case "plan_migration":
		result, err = s.migrationTools.PlanMigration(ctx, stringParams)
	case "validate_migration":
		result, err = s.migrationTools.ValidateMigration(ctx, stringParams)
	case "execute_migration":
		result, err = s.migrationTools.ExecuteMigration(ctx, stringParams)
	default:
		return &types.MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &types.MCPError{
				Code:    -32601,
				Message: "Unknown tool",
			},
		}
	}

	if err != nil {
		return &types.MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &types.MCPError{
				Code:    -32603,
				Message: "Tool execution failed",
				Data:    err.Error(),
			},
		}
	}

	return &types.MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

func (s *MCPStdioServer) sendError(id interface{}, code int, message, data string) {
	response := &types.MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &types.MCPError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}

	responseBytes, _ := json.Marshal(response)
	fmt.Println(string(responseBytes))
}