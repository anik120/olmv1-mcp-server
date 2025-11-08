package types

import (
	"context"

	operatorv1 "github.com/operator-framework/operator-controller/api/v1"
	olmv0types "github.com/operator-framework/operator-lifecycle-manager/olmv0-mcp-server/pkg/types"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type MCPServer struct {
	Config     *rest.Config
	K8sClient  kubernetes.Interface
	V1Client   OperatorV1ClientInterface
	V0Client   olmv0types.OLMClientInterface // For migration purposes
	Port       int
	ReadOnly   bool
	Kubeconfig string
	Toolsets   []string
}

type OperatorV1ClientInterface interface {
	ListClusterExtensions(ctx context.Context) (*operatorv1.ClusterExtensionList, error)
	GetClusterExtension(ctx context.Context, name string) (*operatorv1.ClusterExtension, error)
	ListClusterCatalogs(ctx context.Context) (*operatorv1.ClusterCatalogList, error)
	GetClusterCatalog(ctx context.Context, name string) (*operatorv1.ClusterCatalog, error)
	CreateClusterExtension(ctx context.Context, ce *operatorv1.ClusterExtension) (*operatorv1.ClusterExtension, error)
	UpdateClusterExtension(ctx context.Context, ce *operatorv1.ClusterExtension) (*operatorv1.ClusterExtension, error)
	DeleteClusterExtension(ctx context.Context, name string) error
	ListCRDs(ctx context.Context) (*apiextensionsv1.CustomResourceDefinitionList, error)
	GetCRD(ctx context.Context, name string) (*apiextensionsv1.CustomResourceDefinition, error)
	UpdateCRD(ctx context.Context, crd *apiextensionsv1.CustomResourceDefinition) error
}

// Re-export MCP protocol types from v0 for consistency
type (
	MCPRequest = olmv0types.MCPRequest
	MCPResponse = olmv0types.MCPResponse
	MCPError = olmv0types.MCPError
	MCPTool = olmv0types.MCPTool
	MCPToolResult = olmv0types.MCPToolResult
	MCPContent = olmv0types.MCPContent
)

// Migration types
type MigrationPlan struct {
	SubscriptionsToMigrate []SubscriptionMigration `json:"subscriptionsToMigrate"`
	ClusterExtensions      []ClusterExtensionSpec   `json:"clusterExtensions"`
	Warnings               []string                 `json:"warnings,omitempty"`
	Errors                 []string                 `json:"errors,omitempty"`
}

type SubscriptionMigration struct {
	Namespace     string `json:"namespace"`
	Name          string `json:"name"`
	Package       string `json:"package"`
	Channel       string `json:"channel"`
	CatalogSource string `json:"catalogSource"`
	TargetName    string `json:"targetName"` // Proposed ClusterExtension name
}

type ClusterExtensionSpec struct {
	Name           string `json:"name"`
	Namespace      string `json:"namespace"`
	PackageName    string `json:"packageName"`
	Version        string `json:"version,omitempty"`
	CatalogName    string `json:"catalogName"`
	ServiceAccount string `json:"serviceAccount"`
}

type MigrationResult struct {
	Success           bool                    `json:"success"`
	MigratedCount     int                     `json:"migratedCount"`
	FailedCount       int                     `json:"failedCount"`
	CreatedExtensions []string                `json:"createdExtensions,omitempty"`
	Errors            []MigrationError        `json:"errors,omitempty"`
	Plan              *MigrationPlan          `json:"plan,omitempty"`
}

type MigrationError struct {
	Subscription string `json:"subscription"`
	Error        string `json:"error"`
}

type ToolConfig struct {
	Name        string
	Description string
	Enabled     bool
}

var DefaultToolsets = map[string][]ToolConfig{
	"clusterextension": {
		{Name: "list_cluster_extensions", Description: "List ClusterExtensions", Enabled: true},
		{Name: "get_cluster_extension", Description: "Get ClusterExtension details", Enabled: true},
		{Name: "create_cluster_extension", Description: "Create ClusterExtension", Enabled: true},
		{Name: "update_cluster_extension", Description: "Update ClusterExtension", Enabled: true},
		{Name: "delete_cluster_extension", Description: "Delete ClusterExtension", Enabled: true},
	},
	"clustercatalog": {
		{Name: "list_cluster_catalogs", Description: "List ClusterCatalogs", Enabled: true},
		{Name: "get_cluster_catalog", Description: "Get ClusterCatalog details", Enabled: true},
	},
	"migration": {
		{Name: "plan_migration", Description: "Plan migration from v0 to v1", Enabled: true},
		{Name: "execute_migration", Description: "Execute migration from v0 to v1", Enabled: true},
		{Name: "validate_migration", Description: "Validate migration readiness", Enabled: true},
	},
}