package client

import (
	"context"
	"fmt"

	operatorv1 "github.com/operator-framework/operator-controller/api/v1"
	"github.com/operator-framework/operator-lifecycle-manager/olmv1-mcp-server/pkg/types"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type OperatorV1Client struct {
	client client.Client
}

func NewOperatorV1Client(config *rest.Config) (types.OperatorV1ClientInterface, error) {
	scheme := runtime.NewScheme()
	if err := operatorv1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("failed to add operator v1 types to scheme: %w", err)
	}
	if err := apiextensionsv1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("failed to add apiextensions v1 types to scheme: %w", err)
	}

	c, err := client.New(config, client.Options{
		Scheme: scheme,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create controller-runtime client: %w", err)
	}

	return &OperatorV1Client{client: c}, nil
}

func (c *OperatorV1Client) ListClusterExtensions(ctx context.Context) (*operatorv1.ClusterExtensionList, error) {
	var list operatorv1.ClusterExtensionList
	if err := c.client.List(ctx, &list); err != nil {
		return nil, fmt.Errorf("failed to list ClusterExtensions: %w", err)
	}
	return &list, nil
}

func (c *OperatorV1Client) GetClusterExtension(ctx context.Context, name string) (*operatorv1.ClusterExtension, error) {
	var ce operatorv1.ClusterExtension
	if err := c.client.Get(ctx, client.ObjectKey{Name: name}, &ce); err != nil {
		return nil, fmt.Errorf("failed to get ClusterExtension %s: %w", name, err)
	}
	return &ce, nil
}

func (c *OperatorV1Client) ListClusterCatalogs(ctx context.Context) (*operatorv1.ClusterCatalogList, error) {
	var list operatorv1.ClusterCatalogList
	if err := c.client.List(ctx, &list); err != nil {
		return nil, fmt.Errorf("failed to list ClusterCatalogs: %w", err)
	}
	return &list, nil
}

func (c *OperatorV1Client) GetClusterCatalog(ctx context.Context, name string) (*operatorv1.ClusterCatalog, error) {
	var cc operatorv1.ClusterCatalog
	if err := c.client.Get(ctx, client.ObjectKey{Name: name}, &cc); err != nil {
		return nil, fmt.Errorf("failed to get ClusterCatalog %s: %w", name, err)
	}
	return &cc, nil
}

func (c *OperatorV1Client) CreateClusterExtension(ctx context.Context, ce *operatorv1.ClusterExtension) (*operatorv1.ClusterExtension, error) {
	if err := c.client.Create(ctx, ce); err != nil {
		return nil, fmt.Errorf("failed to create ClusterExtension %s: %w", ce.Name, err)
	}
	return ce, nil
}

func (c *OperatorV1Client) UpdateClusterExtension(ctx context.Context, ce *operatorv1.ClusterExtension) (*operatorv1.ClusterExtension, error) {
	if err := c.client.Update(ctx, ce); err != nil {
		return nil, fmt.Errorf("failed to update ClusterExtension %s: %w", ce.Name, err)
	}
	return ce, nil
}

func (c *OperatorV1Client) DeleteClusterExtension(ctx context.Context, name string) error {
	ce := &operatorv1.ClusterExtension{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
	}
	if err := c.client.Delete(ctx, ce); err != nil {
		return fmt.Errorf("failed to delete ClusterExtension %s: %w", name, err)
	}
	return nil
}

func (c *OperatorV1Client) ListCRDs(ctx context.Context) (*apiextensionsv1.CustomResourceDefinitionList, error) {
	var list apiextensionsv1.CustomResourceDefinitionList
	if err := c.client.List(ctx, &list); err != nil {
		return nil, fmt.Errorf("failed to list CRDs: %w", err)
	}
	return &list, nil
}

func (c *OperatorV1Client) GetCRD(ctx context.Context, name string) (*apiextensionsv1.CustomResourceDefinition, error) {
	var crd apiextensionsv1.CustomResourceDefinition
	if err := c.client.Get(ctx, client.ObjectKey{Name: name}, &crd); err != nil {
		return nil, fmt.Errorf("failed to get CRD %s: %w", name, err)
	}
	return &crd, nil
}

func (c *OperatorV1Client) UpdateCRD(ctx context.Context, crd *apiextensionsv1.CustomResourceDefinition) error {
	if err := c.client.Update(ctx, crd); err != nil {
		return fmt.Errorf("failed to update CRD %s: %w", crd.Name, err)
	}
	return nil
}