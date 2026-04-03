package service

import (
	"context"
	"encoding/base64"
	"fmt"

	kms "cloud.google.com/go/kms/apiv1"
	"cloud.google.com/go/kms/apiv1/kmspb"

	"contoso-common/config"
	"contoso-common/logging"
)

// KMSService handles encryption and decryption using Cloud KMS
type KMSService struct {
	client    *kms.KeyManagementClient
	keyName   string
	projectID string
	location  string
	keyRing   string
	cryptoKey string
}

// NewKMSService creates a new KMS service
func NewKMSService(ctx context.Context, cfg *config.KMSConfig) (*KMSService, error) {
	client, err := kms.NewKeyManagementClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create KMS client: %w", err)
	}

	keyName := fmt.Sprintf("projects/%s/locations/%s/keyRings/%s/cryptoKeys/%s",
		cfg.ProjectID, cfg.Location, cfg.KeyRing, cfg.CryptoKey)

	return &KMSService{
		client:    client,
		keyName:   keyName,
		projectID: cfg.ProjectID,
		location:  cfg.Location,
		keyRing:   cfg.KeyRing,
		cryptoKey: cfg.CryptoKey,
	}, nil
}

// TestConnection verifies access to the KMS key
func (k *KMSService) TestConnection(ctx context.Context) error {
	_, err := k.client.GetCryptoKey(ctx, &kmspb.GetCryptoKeyRequest{Name: k.keyName})
	if err != nil {
		return fmt.Errorf("failed to access KMS key: %w", err)
	}
	logging.Info("kms", "KMS connection test successful", map[string]any{
		"key_name":   k.keyName,
		"project_id": k.projectID,
	})
	return nil
}

// Encrypt encrypts plaintext using KMS and returns a base64-encoded ciphertext
func (k *KMSService) Encrypt(ctx context.Context, plaintext []byte) (string, error) {
	result, err := k.client.Encrypt(ctx, &kmspb.EncryptRequest{
		Name:      k.keyName,
		Plaintext: plaintext,
	})
	if err != nil {
		return "", fmt.Errorf("failed to encrypt data: %w", err)
	}
	return base64.StdEncoding.EncodeToString(result.Ciphertext), nil
}

// EncryptString encrypts a string using KMS
func (k *KMSService) EncryptString(ctx context.Context, plaintext string) (string, error) {
	return k.Encrypt(ctx, []byte(plaintext))
}

// Decrypt decrypts a base64-encoded ciphertext using KMS
func (k *KMSService) Decrypt(ctx context.Context, ciphertextBase64 string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode ciphertext: %w", err)
	}
	result, err := k.client.Decrypt(ctx, &kmspb.DecryptRequest{
		Name:       k.keyName,
		Ciphertext: ciphertext,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data: %w", err)
	}
	return result.Plaintext, nil
}

// EncryptSensitiveData encrypts a map of sensitive fields
func (k *KMSService) EncryptSensitiveData(ctx context.Context, data map[string]any) (map[string]string, error) {
	encrypted := make(map[string]string, len(data))
	for key, value := range data {
		ciphertext, err := k.EncryptString(ctx, fmt.Sprintf("%v", value))
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt field %s: %w", key, err)
		}
		encrypted[key] = ciphertext
	}
	logging.Info("kms", "Sensitive data encrypted", map[string]any{"field_count": len(encrypted)})
	return encrypted, nil
}

// Close closes the KMS client
func (k *KMSService) Close() error {
	if k.client != nil {
		return k.client.Close()
	}
	return nil
}
