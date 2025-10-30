package main

import (
	"fmt"
	"os"
	"path/filepath"

	v1client "github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/client"
	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/server"
	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/types"
	v0client "github.com/operator-framework/operator-lifecycle-manager/olmv0-mcp-server/pkg/client"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	kubeconfig string
	readOnly   bool
	toolsets   []string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "olmv1-mcp-server",
		Short: "OLM v1 MCP Server - Model Context Protocol server for Operator Lifecycle Manager v1",
		Long: `OLM v1 MCP Server provides a Model Context Protocol interface to interact with
Operator Lifecycle Manager v1 resources in a Kubernetes cluster.

This server exposes tools to list, get, create, update, and delete OLM v1 resources including:
- ClusterExtensions
- ClusterCatalogs

It also provides migration tools to help convert OLM v0 resources (Subscriptions)
to OLM v1 resources (ClusterExtensions).

It follows the same pattern as the olmv0-mcp-server but focuses specifically
on OLM v1 resources and migration capabilities.`,
		Run: runServer,
	}

	rootCmd.Flags().StringVar(&kubeconfig, "kubeconfig", "", "Path to kubeconfig file (default: $HOME/.kube/config)")
	rootCmd.Flags().BoolVar(&readOnly, "read-only", true, "Prevent write operations (default: true)")
	rootCmd.Flags().StringSliceVar(&toolsets, "toolsets", []string{"clusterextension", "clustercatalog", "migration"}, "Enable specific toolsets")

	if err := rootCmd.Execute(); err != nil {
		logrus.Fatal(err)
	}
}

func runServer(cmd *cobra.Command, args []string) {
	logrus.Info("Starting OLM v1 MCP Server")

	config, err := getKubeConfig(kubeconfig)
	if err != nil {
		logrus.Fatalf("Error getting kubeconfig: %v", err)
	}

	k8sClient, err := kubernetes.NewForConfig(config)
	if err != nil {
		logrus.Fatalf("Error creating Kubernetes client: %v", err)
	}

	v1Client, err := v1client.NewOperatorV1Client(config)
	if err != nil {
		logrus.Fatalf("Error creating OLM v1 client: %v", err)
	}

	v0Client, err := v0client.NewOLMClient(config)
	if err != nil {
		logrus.Fatalf("Error creating OLM v0 client (for migration): %v", err)
	}

	mcpServer := &types.MCPServer{
		Config:     config,
		K8sClient:  k8sClient,
		V1Client:   v1Client,
		V0Client:   v0Client,
		ReadOnly:   readOnly,
		Kubeconfig: kubeconfig,
		Toolsets:   toolsets,
	}

	logrus.Info("Starting MCP server with stdio transport")
	stdioServer := server.NewMCPStdioServer(mcpServer)
	if err := stdioServer.Start(); err != nil {
		logrus.Fatalf("Error starting stdio server: %v", err)
	}
}

func getKubeConfig(kubeconfigPath string) (*rest.Config, error) {
	if kubeconfigPath == "" {
		if config, err := rest.InClusterConfig(); err == nil {
			logrus.Info("Using in-cluster configuration")
			return config, nil
		}

		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("error getting user home directory: %v", err)
		}
		kubeconfigPath = filepath.Join(homeDir, ".kube", "config")
	}

	logrus.Infof("Using kubeconfig: %s", kubeconfigPath)
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("error building config from kubeconfig: %v", err)
	}

	return config, nil
}

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)
}