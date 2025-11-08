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

type MigrationTools struct {
	server *types.MCPServer
}

func NewMigrationTools(server *types.MCPServer) *MigrationTools {
	return &MigrationTools{server: server}
}

// cleanupCRDOwnership removes OLMv0 ownership labels and annotations from CRDs
// to allow OLMv1 to adopt them
func (t *MigrationTools) cleanupCRDOwnership(ctx context.Context, namespace, operatorName string) (int, error) {
	crds, err := t.server.V1Client.ListCRDs(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to list CRDs: %w", err)
	}

	cleanedCount := 0
	for i := range crds.Items {
		crd := &crds.Items[i]
		needsUpdate := false

		// Check if this CRD has OLMv0 ownership labels/annotations
		if crd.Labels != nil {
			// Remove OLMv0 ownership labels
			labelKey := fmt.Sprintf("operators.coreos.com/%s.%s", operatorName, namespace)
			if _, exists := crd.Labels[labelKey]; exists {
				delete(crd.Labels, labelKey)
				needsUpdate = true
			}
			if _, exists := crd.Labels["olm.managed"]; exists {
				delete(crd.Labels, "olm.managed")
				needsUpdate = true
			}
		}

		if crd.Annotations != nil {
			// Remove OLMv0 installation annotations
			for key := range crd.Annotations {
				if strings.HasPrefix(key, "operatorframework.io/installed-alongside-") {
					delete(crd.Annotations, key)
					needsUpdate = true
				}
			}
		}

		// Update the CRD if needed
		if needsUpdate {
			if err := t.server.V1Client.UpdateCRD(ctx, crd); err != nil {
				return cleanedCount, fmt.Errorf("failed to update CRD %s: %w", crd.Name, err)
			}
			cleanedCount++
		}
	}

	return cleanedCount, nil
}

func (t *MigrationTools) PlanMigration(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	namespace := params["namespace"]
	if namespace == "" {
		namespace = "default"
	}

	// Get all subscriptions from v0
	subscriptions, err := t.server.V0Client.ListSubscriptions(ctx, namespace)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error listing v0 Subscriptions: %v", err),
			}},
			IsError: true,
		}, nil
	}

	plan := &types.MigrationPlan{
		SubscriptionsToMigrate: []types.SubscriptionMigration{},
		ClusterExtensions:      []types.ClusterExtensionSpec{},
		Warnings:               []string{},
		Errors:                 []string{},
	}

	// Get available catalogs in v1
	catalogs, err := t.server.V1Client.ListClusterCatalogs(ctx)
	if err != nil {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf("Could not list ClusterCatalogs: %v", err))
	}

	catalogMap := make(map[string]string)
	if catalogs != nil {
		for _, catalog := range catalogs.Items {
			catalogMap[catalog.Name] = catalog.Name
		}
	}

	// Process each subscription
	for _, sub := range subscriptions.Items {
		migration := types.SubscriptionMigration{
			Namespace:     sub.Namespace,
			Name:          sub.Name,
			Package:       sub.Spec.Package,
			Channel:       sub.Spec.Channel,
			CatalogSource: sub.Spec.CatalogSource,
			TargetName:    fmt.Sprintf("%s-extension", sub.Spec.Package), // Generate ClusterExtension name
		}

		// Map v0 CatalogSource to v1 ClusterCatalog
		catalogName := sub.Spec.CatalogSource
		if _, exists := catalogMap[catalogName]; !exists {
			// Try common mappings
			switch catalogName {
			case "operatorhubio-catalog":
				catalogName = "operatorhub"
			case "certified-operators":
				catalogName = "certified-operators"
			case "redhat-operators":
				catalogName = "redhat-operators"
			case "community-operators":
				catalogName = "community-operators"
			default:
				plan.Warnings = append(plan.Warnings,
					fmt.Sprintf("Subscription %s references unknown CatalogSource %s, defaulting to 'operatorhub'",
						sub.Name, sub.Spec.CatalogSource))
				catalogName = "operatorhub"
			}
		}

		// Create ClusterExtension spec
		ceSpec := types.ClusterExtensionSpec{
			Name:           migration.TargetName,
			Namespace:      sub.Namespace,
			PackageName:    sub.Spec.Package,
			CatalogName:    catalogName,
			ServiceAccount: "default", // Default service account, user should review
		}

		// Check for installed CSV version
		if sub.Status.InstalledCSV != "" {
			csvs, err := t.server.V0Client.ListClusterServiceVersions(ctx, sub.Namespace)
			if err == nil {
				for _, csv := range csvs.Items {
					if csv.Name == sub.Status.InstalledCSV {
						ceSpec.Version = csv.Spec.Version.String()
						break
					}
				}
			}
		}

		plan.SubscriptionsToMigrate = append(plan.SubscriptionsToMigrate, migration)
		plan.ClusterExtensions = append(plan.ClusterExtensions, ceSpec)
	}

	// Add warnings about manual steps
	if len(plan.SubscriptionsToMigrate) > 0 {
		plan.Warnings = append(plan.Warnings,
			"Please ensure appropriate ServiceAccounts exist and have necessary permissions")
		plan.Warnings = append(plan.Warnings,
			"Review the generated ClusterExtension names and namespaces")
		plan.Warnings = append(plan.Warnings,
			"Backup your v0 resources before migration")
		plan.Warnings = append(plan.Warnings,
			"Test the migration in a non-production environment first")
	}

	// Format the result
	jsonData, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error marshaling migration plan: %v", err),
			}},
			IsError: true,
		}, nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Migration Plan for namespace '%s':\n\n", namespace))
	result.WriteString(fmt.Sprintf("Subscriptions to migrate: %d\n", len(plan.SubscriptionsToMigrate)))
	result.WriteString(fmt.Sprintf("ClusterExtensions to create: %d\n\n", len(plan.ClusterExtensions)))

	if len(plan.Warnings) > 0 {
		result.WriteString("⚠️  Warnings:\n")
		for _, warning := range plan.Warnings {
			result.WriteString(fmt.Sprintf("  - %s\n", warning))
		}
		result.WriteString("\n")
	}

	if len(plan.Errors) > 0 {
		result.WriteString("❌ Errors:\n")
		for _, error := range plan.Errors {
			result.WriteString(fmt.Sprintf("  - %s\n", error))
		}
		result.WriteString("\n")
	}

	result.WriteString("📋 Migration Summary:\n")
	for i, migration := range plan.SubscriptionsToMigrate {
		ceSpec := plan.ClusterExtensions[i]
		result.WriteString(fmt.Sprintf("  %s/%s → ClusterExtension/%s\n",
			migration.Namespace, migration.Name, ceSpec.Name))
		result.WriteString(fmt.Sprintf("    Package: %s, Catalog: %s\n",
			ceSpec.PackageName, ceSpec.CatalogName))
	}

	result.WriteString("\n📄 Full Migration Plan (JSON):\n")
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

func (t *MigrationTools) ValidateMigration(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	namespace := params["namespace"]
	if namespace == "" {
		namespace = "default"
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Migration Validation for namespace '%s':\n\n", namespace))

	issues := []string{}
	checks := []string{}

	// Check 1: V1 operator-controller is installed
	_, err := t.server.V1Client.ListClusterExtensions(ctx)
	if err != nil {
		issues = append(issues, "❌ operator-controller (v1) is not accessible or not installed")
	} else {
		checks = append(checks, "✅ operator-controller (v1) is accessible")
	}

	// Check 2: V0 OLM is accessible
	_, err = t.server.V0Client.ListSubscriptions(ctx, namespace)
	if err != nil {
		issues = append(issues, "❌ OLM v0 is not accessible")
	} else {
		checks = append(checks, "✅ OLM v0 is accessible")
	}

	// Check 3: ClusterCatalogs are available
	catalogs, err := t.server.V1Client.ListClusterCatalogs(ctx)
	if err != nil {
		issues = append(issues, "❌ Cannot access ClusterCatalogs")
	} else if len(catalogs.Items) == 0 {
		issues = append(issues, "⚠️  No ClusterCatalogs found - you may need to create them first")
	} else {
		checks = append(checks, fmt.Sprintf("✅ Found %d ClusterCatalog(s)", len(catalogs.Items)))
		for _, catalog := range catalogs.Items {
			serving := false
			for _, cond := range catalog.Status.Conditions {
				if cond.Type == "Serving" && cond.Status == "True" {
					serving = true
					break
				}
			}
			if serving {
				checks = append(checks, fmt.Sprintf("  ✅ ClusterCatalog '%s' is serving", catalog.Name))
			} else {
				issues = append(issues, fmt.Sprintf("  ⚠️  ClusterCatalog '%s' is not serving", catalog.Name))
			}
		}
	}

	// Check 4: ServiceAccount permissions
	issues = append(issues, "⚠️  Manual check required: Ensure ServiceAccounts have appropriate RBAC permissions for ClusterExtensions")

	// Check 5: Check existing ClusterExtensions to avoid conflicts
	extensions, err := t.server.V1Client.ListClusterExtensions(ctx)
	if err == nil && len(extensions.Items) > 0 {
		checks = append(checks, fmt.Sprintf("ℹ️  Found %d existing ClusterExtension(s)", len(extensions.Items)))
		for _, ext := range extensions.Items {
			checks = append(checks, fmt.Sprintf("  - %s (namespace: %s)", ext.Name, ext.Spec.Namespace))
		}
	}

	// Output results
	result.WriteString("✅ Validation Checks Passed:\n")
	for _, check := range checks {
		result.WriteString(fmt.Sprintf("  %s\n", check))
	}

	if len(issues) > 0 {
		result.WriteString("\n⚠️  Issues Found:\n")
		for _, issue := range issues {
			result.WriteString(fmt.Sprintf("  %s\n", issue))
		}
	}

	result.WriteString("\n📋 Next Steps:\n")
	result.WriteString("  1. Resolve any issues listed above\n")
	result.WriteString("  2. Run 'plan_migration' to see what will be migrated\n")
	result.WriteString("  3. Create necessary ServiceAccounts with proper RBAC\n")
	result.WriteString("  4. Run 'execute_migration' to perform the migration\n")

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: result.String(),
		}},
	}, nil
}

func (t *MigrationTools) ExecuteMigration(ctx context.Context, params map[string]string) (*types.MCPToolResult, error) {
	if t.server.ReadOnly {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: "Error: Server is in read-only mode. Cannot execute migration.",
			}},
			IsError: true,
		}, nil
	}

	namespace := params["namespace"]
	if namespace == "" {
		namespace = "default"
	}

	dryRun := params["dryRun"] == "true"

	// First, get the migration plan
	planResult, err := t.PlanMigration(ctx, params)
	if err != nil {
		return planResult, err
	}

	// Parse the plan from the result (this is a bit hacky, but works for now)
	subscriptions, err := t.server.V0Client.ListSubscriptions(ctx, namespace)
	if err != nil {
		return &types.MCPToolResult{
			Content: []types.MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("Error listing v0 Subscriptions: %v", err),
			}},
			IsError: true,
		}, nil
	}

	result := &types.MigrationResult{
		Success:           true,
		MigratedCount:     0,
		FailedCount:       0,
		CreatedExtensions: []string{},
		Errors:            []types.MigrationError{},
	}

	var output strings.Builder
	if dryRun {
		output.WriteString("🔍 DRY RUN - Migration Execution Preview:\n\n")
	} else {
		output.WriteString("🚀 Executing Migration:\n\n")
	}

	// Get available catalogs
	catalogs, err := t.server.V1Client.ListClusterCatalogs(ctx)
	if err != nil {
		result.Errors = append(result.Errors, types.MigrationError{
			Subscription: "system",
			Error:        fmt.Sprintf("Could not list ClusterCatalogs: %v", err),
		})
	}

	catalogMap := make(map[string]string)
	if catalogs != nil {
		for _, catalog := range catalogs.Items {
			catalogMap[catalog.Name] = catalog.Name
		}
	}

	// Clean up CRD ownership labels before migration
	output.WriteString("🧹 Cleaning up CRD ownership labels from OLMv0...\n")
	totalCleaned := 0
	for _, sub := range subscriptions.Items {
		if !dryRun {
			cleanedCount, err := t.cleanupCRDOwnership(ctx, sub.Namespace, sub.Spec.Package)
			if err != nil {
				output.WriteString(fmt.Sprintf("  ⚠️  Warning: Failed to clean CRDs for %s: %v\n", sub.Spec.Package, err))
			} else if cleanedCount > 0 {
				output.WriteString(fmt.Sprintf("  ✅ Cleaned %d CRD(s) for %s\n", cleanedCount, sub.Spec.Package))
				totalCleaned += cleanedCount
			}
		} else {
			output.WriteString(fmt.Sprintf("  📝 Would clean CRD ownership labels for %s\n", sub.Spec.Package))
		}
	}
	if totalCleaned > 0 {
		output.WriteString(fmt.Sprintf("\n✅ Total CRDs cleaned: %d\n\n", totalCleaned))
	}

	// Process each subscription
	for _, sub := range subscriptions.Items {
		extName := fmt.Sprintf("%s-extension", sub.Spec.Package)
		output.WriteString(fmt.Sprintf("Processing Subscription: %s/%s\n", sub.Namespace, sub.Name))

		// Map catalog
		catalogName := sub.Spec.CatalogSource
		if _, exists := catalogMap[catalogName]; !exists {
			switch catalogName {
			case "operatorhubio-catalog":
				catalogName = "operatorhub"
			default:
				catalogName = "operatorhub"
			}
		}

		// Create ClusterExtension
		extension := &operatorv1.ClusterExtension{
			ObjectMeta: metav1.ObjectMeta{
				Name: extName,
				Annotations: map[string]string{
					"migration.olm.operatorframework.io/source-subscription": fmt.Sprintf("%s/%s", sub.Namespace, sub.Name),
					"migration.olm.operatorframework.io/migrated-at":         metav1.Now().Format("2006-01-02T15:04:05Z"),
				},
			},
			Spec: operatorv1.ClusterExtensionSpec{
				Namespace: sub.Namespace,
				ServiceAccount: operatorv1.ServiceAccountReference{
					Name: "default", // Should be configurable
				},
				Source: operatorv1.SourceConfig{
					SourceType: operatorv1.SourceTypeCatalog,
					Catalog: &operatorv1.CatalogFilter{
						PackageName: sub.Spec.Package,
						// Note: v1 API uses version instead of channel
					},
				},
			},
		}

		if !dryRun {
			// Create the ClusterExtension
			_, err := t.server.V1Client.CreateClusterExtension(ctx, extension)
			if err != nil {
				result.FailedCount++
				result.Errors = append(result.Errors, types.MigrationError{
					Subscription: fmt.Sprintf("%s/%s", sub.Namespace, sub.Name),
					Error:        err.Error(),
				})
				output.WriteString(fmt.Sprintf("  ❌ Failed to create ClusterExtension '%s': %v\n", extName, err))
			} else {
				result.MigratedCount++
				result.CreatedExtensions = append(result.CreatedExtensions, extName)
				output.WriteString(fmt.Sprintf("  ✅ Created ClusterExtension '%s'\n", extName))
			}
		} else {
			output.WriteString(fmt.Sprintf("  📝 Would create ClusterExtension '%s'\n", extName))
			output.WriteString(fmt.Sprintf("    Package: %s, Catalog: %s\n",
				sub.Spec.Package, catalogName))
		}
	}

	if result.FailedCount > 0 {
		result.Success = false
	}

	// Summary
	output.WriteString("\n📊 Migration Summary:\n")
	if !dryRun {
		output.WriteString(fmt.Sprintf("  Successfully migrated: %d\n", result.MigratedCount))
		output.WriteString(fmt.Sprintf("  Failed: %d\n", result.FailedCount))
	} else {
		output.WriteString(fmt.Sprintf("  Would migrate: %d subscriptions\n", len(subscriptions.Items)))
	}

	if len(result.Errors) > 0 {
		output.WriteString("\n❌ Errors:\n")
		for _, migErr := range result.Errors {
			output.WriteString(fmt.Sprintf("  - %s: %s\n", migErr.Subscription, migErr.Error))
		}
	}

	if !dryRun && result.Success {
		output.WriteString("\n⚠️  Important Next Steps:\n")
		output.WriteString("  1. Verify that all ClusterExtensions are installing correctly\n")
		output.WriteString("  2. Once ClusterExtensions are ready, you can safely remove the old Subscriptions\n")
		output.WriteString("  3. Monitor the ClusterExtensions for any issues\n")
		output.WriteString("  4. Update any automation or scripts to use ClusterExtensions instead of Subscriptions\n")
	}

	return &types.MCPToolResult{
		Content: []types.MCPContent{{
			Type: "text",
			Text: output.String(),
		}},
	}, nil
}
