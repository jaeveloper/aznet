package azure

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

type Client struct {
	Cred *azidentity.DefaultAzureCredential
}

func NewClient() *Client {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to get credentials: %v", err)
	}

	return &Client{
		Cred: cred,
	}
}

// Optional: sanity check
func (c *Client) Validate(ctx context.Context) error {
	// If needed later
	return nil
}
