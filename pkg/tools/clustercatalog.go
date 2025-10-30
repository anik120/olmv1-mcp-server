package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/types"
)

type ClusterCatalogTools struct {
	server *types.MCPServer
}

func NewClusterCatalogTools(server *types.MCPServer) *ClusterCatalogTools {
	return &ClusterCatalogTools{server: server}
}

func (t *ClusterCatalogTools) ListClusterCatalogs(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	catalogs, err := t.server.V1Client.ListClusterCatalogs(ctx)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error listing ClusterCatalogs: %v", err),
			}},
			IsError: true,
		}, nil
	}

	var result strings.Builder
	result.WriteString("ClusterCatalogs:\n\n")

	if len(catalogs.Items) == 0 {
		result.WriteString("No ClusterCatalogs found.\n")
	} else {
		result.WriteString("NAME\tSOURCE_TYPE\tIMAGE\tAVAILABILITY\tLAST_UNPACKED\n")
		for _, catalog := range catalogs.Items {
			sourceType := string(catalog.Spec.Source.Type)
			image := ""
			if catalog.Spec.Source.Image != nil {
				image = catalog.Spec.Source.Image.Ref
			}

			availability := "Unknown"
			if catalog.Status.Conditions != nil {
				for _, cond := range catalog.Status.Conditions {
					if cond.Type == "Serving" {
						if cond.Status == "True" {
							availability = "Available"
						} else {
							availability = "Unavailable"
						}
						break
					}
				}
			}

			lastUnpacked := ""
			if catalog.Status.LastUnpacked != nil {
				lastUnpacked = catalog.Status.LastUnpacked.Format("2006-01-02 15:04:05")
			}

			result.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\n",
				catalog.Name,
				sourceType,
				image,
				availability,
				lastUnpacked,
			))
		}
	}

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: result.String(),
		}},
	}, nil
}

func (t *ClusterCatalogTools) GetClusterCatalog(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	name := params["name"]
	if name == "" {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: "Error: 'name' parameter is required",
			}},
			IsError: true,
		}, nil
	}

	catalog, err := t.server.V1Client.GetClusterCatalog(ctx, name)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error getting ClusterCatalog '%s': %v", name, err),
			}},
			IsError: true,
		}, nil
	}

	jsonData, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error marshaling ClusterCatalog to JSON: %v", err),
			}},
			IsError: true,
		}, nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("ClusterCatalog: %s\n\n", name))
	result.WriteString("Basic Info:\n")
	result.WriteString(fmt.Sprintf("  Name: %s\n", catalog.Name))
	result.WriteString(fmt.Sprintf("  Source Type: %s\n", catalog.Spec.Source.Type))

	if catalog.Spec.Source.Image != nil {
		result.WriteString(fmt.Sprintf("  Image: %s\n", catalog.Spec.Source.Image.Ref))
		// Note: v1 API may not have all the fields that v0 had
	}

	// Status information
	result.WriteString("\nStatus:\n")
	if catalog.Status.LastUnpacked != nil {
		result.WriteString(fmt.Sprintf("  Last Unpacked: %s\n", catalog.Status.LastUnpacked.Format("2006-01-02 15:04:05 UTC")))
	}

	if catalog.Status.Conditions != nil {
		result.WriteString("  Conditions:\n")
		for _, cond := range catalog.Status.Conditions {
			result.WriteString(fmt.Sprintf("    %s: %s (%s)\n", cond.Type, cond.Status, cond.Reason))
			if cond.Message != "" {
				result.WriteString(fmt.Sprintf("      Message: %s\n", cond.Message))
			}
		}
	}

	if catalog.Status.ResolvedSource != nil {
		result.WriteString(fmt.Sprintf("  Resolved Image: %s\n", catalog.Status.ResolvedSource.Image.Ref))
	}

	result.WriteString("\nFull JSON representation:\n")
	result.WriteString("```json\n")
	result.WriteString(string(jsonData))
	result.WriteString("\n```\n")

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: result.String(),
		}},
	}, nil
}