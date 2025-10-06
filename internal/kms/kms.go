package kms

import (
	"context"

	"github.com/pkg/errors"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack"
)

type KmsUnsealer struct {
	config Config
	client *golangsdk.ServiceClient
}

func NewKmsUnsealer(config Config) (*KmsUnsealer, error) {
	client, err := getServiceClient(config)
	if err != nil {
		return nil, err
	}

	return &KmsUnsealer{config: config, client: client}, nil
}

func (u *KmsUnsealer) Encrypt(ctx context.Context, plaintext []byte) ([]byte, error) {
	return nil, nil
}

func (u *KmsUnsealer) Decrypt(ctx context.Context, ciphertext []byte) ([]byte, error) {
	return nil, nil
}

func getServiceClient(config Config) (*golangsdk.ServiceClient, error) {
	authOpts := golangsdk.AKSKAuthOptions{
		IdentityEndpoint: config.GetIdentityEndpoint(),
		AccessKey:        config.AccessKey,
		SecretKey:        config.SecretKey,
	}

	endpointOpts := golangsdk.EndpointOpts{
		Region: config.Region,
	}

	providerClient, err := openstack.AuthenticatedClient(authOpts)
	if err != nil {
		return nil, errors.Wrap(err, "creating an opentelekomcloud provider client failed")
	}

	kmsServiceClient, err := openstack.NewKMSV1(providerClient, endpointOpts)
	if err != nil {
		return nil, errors.Wrap(err, "creating an opentelekomcloud kms service client failed")
	}

	return kmsServiceClient, nil
}
