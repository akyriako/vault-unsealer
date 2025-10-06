package kms

import (
	"context"
	"fmt"
)

type Unsealer interface {
	Encrypt(ctx context.Context, plaintext []byte) ([]byte, error)
	Decrypt(ctx context.Context, ciphertext []byte) ([]byte, error)
}

type Config struct {
	AuthConfig
	LogLevel         int    `env:"LOG_LEVEL" envDefault:"0"`
	KmsKeyIdentifier string `env:"KMS_KEY_IDENTIFIER,required"`
}

type AuthConfig struct {
	Region    string `env:"OTC_REGION" envDefault:"eu-de"`
	Domain    string `env:"OTC_DOMAIN,required"`
	Project   string `env:"OTC_PROJECT,required"`
	AccessKey string `env:"OTC_ACCESS_KEY,required"`
	SecretKey string `env:"OTC_SECRET_KEY,required"`
}

func (c AuthConfig) GetIdentityEndpoint() string {
	return fmt.Sprintf("https://iam.%s.otc.t-systems.com/v3", c.Region)
}
