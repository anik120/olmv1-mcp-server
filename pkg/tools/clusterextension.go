package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	operatorv1 "github.com/operator-framework/operator-controller/api/v1"
	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ClusterExtensionTools struct {
	server *types.MCPServer
}

func NewClusterExtensionTools(server *types.MCPServer) *ClusterExtensionTools {
	return &ClusterExtensionTools{server: server}
}

func (t *ClusterExtensionTools) ListClusterExtensions(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	extensions, err := t.server.V1Client.ListClusterExtensions(ctx)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error listing ClusterExtensions: %v", err),
			}},
			IsError: true,
		}, nil
	}

	var result strings.Builder
	result.WriteString("ClusterExtensions:\n\n")

	if len(extensions.Items) == 0 {
		result.WriteString("No ClusterExtensions found.\n")
	} else {
		result.WriteString("NAME\tNAMESPACE\tPACKAGE\tVERSION\tSTATUS\n")
		for _, ext := range extensions.Items {
			packageName := ""
			version := ""
			if ext.Spec.Source.Catalog != nil {
				packageName = ext.Spec.Source.Catalog.PackageName
				version = ext.Spec.Source.Catalog.Version
			}

			status := "Unknown"
			for _, cond := range ext.Status.Conditions {
				if cond.Type == "Installed" && cond.Status == metav1.ConditionTrue {
					status = "Installed"
					break
				}
			}

			result.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\n",
				ext.Name,
				ext.Spec.Namespace,
				packageName,
				version,
				status,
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

func (t *ClusterExtensionTools) GetClusterExtension(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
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

	extension, err := t.server.V1Client.GetClusterExtension(ctx, name)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error getting ClusterExtension '%s': %v", name, err),
			}},
			IsError: true,
		}, nil
	}

	jsonData, err := json.MarshalIndent(extension, "", "  ")
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error marshaling ClusterExtension to JSON: %v", err),
			}},
			IsError: true,
		}, nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("ClusterExtension: %s\n\n", name))
	result.WriteString("Basic Info:\n")
	result.WriteString(fmt.Sprintf("  Name: %s\n", extension.Name))
	result.WriteString(fmt.Sprintf("  Namespace: %s\n", extension.Spec.Namespace))
	result.WriteString(fmt.Sprintf("  Service Account: %s\n", extension.Spec.ServiceAccount.Name))

	if extension.Spec.Source.Catalog != nil {
		result.WriteString(fmt.Sprintf("  Package: %s\n", extension.Spec.Source.Catalog.PackageName))
		result.WriteString(fmt.Sprintf("  Version: %s\n", extension.Spec.Source.Catalog.Version))
	}

	// Status information
	result.WriteString("\nStatus:\n")
	for _, cond := range extension.Status.Conditions {
		result.WriteString(fmt.Sprintf("  %s: %s (%s)\n", cond.Type, cond.Status, cond.Reason))
		if cond.Message != "" {
			result.WriteString(fmt.Sprintf("    Message: %s\n", cond.Message))
		}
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

func (t *ClusterExtensionTools) CreateClusterExtension(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	if t.server.ReadOnly {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: "Error: Server is in read-only mode. Cannot create ClusterExtensions.",
			}},
			IsError: true,
		}, nil
	}

	name := params["name"]
	namespace := params["namespace"]
	packageName := params["packageName"]
	serviceAccount := params["serviceAccount"]

	if name == "" || namespace == "" || packageName == "" || serviceAccount == "" {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: "Error: 'name', 'namespace', 'packageName', and 'serviceAccount' parameters are required",
			}},
			IsError: true,
		}, nil
	}

	extension := &operatorv1.ClusterExtension{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
		Spec: operatorv1.ClusterExtensionSpec{
			Namespace: namespace,
			ServiceAccount: operatorv1.ServiceAccountReference{
				Name: serviceAccount,
			},
			Source: operatorv1.SourceConfig{
				SourceType: operatorv1.SourceTypeCatalog,
				Catalog: &operatorv1.CatalogFilter{
					PackageName: packageName,
				},
			},
		},
	}

	// Optional parameters
	if version := params["version"]; version != "" {
		extension.Spec.Source.Catalog.Version = version
	}

	createdExtension, err := t.server.V1Client.CreateClusterExtension(ctx, extension)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error creating ClusterExtension '%s': %v", name, err),
			}},
			IsError: true,
		}, nil
	}

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: fmt.Sprintf("Successfully created ClusterExtension '%s' in namespace '%s'", createdExtension.Name, createdExtension.Spec.Namespace),
		}},
	}, nil
}

func (t *ClusterExtensionTools) UpdateClusterExtension(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	if t.server.ReadOnly {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: "Error: Server is in read-only mode. Cannot update ClusterExtensions.",
			}},
			IsError: true,
		}, nil
	}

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

	// Get existing extension
	extension, err := t.server.V1Client.GetClusterExtension(ctx, name)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error getting ClusterExtension '%s': %v", name, err),
			}},
			IsError: true,
		}, nil
	}

	// Update fields if provided
	if version := params["version"]; version != "" && extension.Spec.Source.Catalog != nil {
		extension.Spec.Source.Catalog.Version = version
	}

	updatedExtension, err := t.server.V1Client.UpdateClusterExtension(ctx, extension)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error updating ClusterExtension '%s': %v", name, err),
			}},
			IsError: true,
		}, nil
	}

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: fmt.Sprintf("Successfully updated ClusterExtension '%s'", updatedExtension.Name),
		}},
	}, nil
}

func (t *ClusterExtensionTools) DeleteClusterExtension(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	if t.server.ReadOnly {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: "Error: Server is in read-only mode. Cannot delete ClusterExtensions.",
			}},
			IsError: true,
		}, nil
	}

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

	if err := t.server.V1Client.DeleteClusterExtension(ctx, name); err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error deleting ClusterExtension '%s': %v", name, err),
			}},
			IsError: true,
		}, nil
	}

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: fmt.Sprintf("Successfully deleted ClusterExtension '%s'", name),
		}},
	}, nil
}