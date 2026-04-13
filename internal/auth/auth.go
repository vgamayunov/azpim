package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

// NewCredential creates an AzureCLICredential for users who have already run `az login`.
func NewCredential() (azcore.TokenCredential, error) {
	cred, err := azidentity.NewAzureCLICredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure CLI credential (have you run 'az login'?): %w", err)
	}
	return cred, nil
}

// jwtClaims is a minimal struct for decoding JWT token claims.
type jwtClaims struct {
	OID string `json:"oid"`
	Sub string `json:"sub"`
}

// GetCurrentPrincipalID retrieves the current user's Azure AD Object ID (principal ID)
// by requesting a token and decoding its JWT claims.
func GetCurrentPrincipalID(ctx context.Context, cred azcore.TokenCredential) (string, error) {
	// Request a token for Azure Resource Manager
	token, err := cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return "", fmt.Errorf("failed to get token: %w", err)
	}

	// Decode the JWT to extract the oid claim
	principalID, err := extractOIDFromJWT(token.Token)
	if err != nil {
		return "", fmt.Errorf("failed to extract principal ID from token: %w", err)
	}

	return principalID, nil
}

// extractOIDFromJWT decodes a JWT access token (without verification) and extracts the "oid" claim.
func extractOIDFromJWT(tokenStr string) (string, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid JWT: expected 3 parts, got %d", len(parts))
	}

	// Decode the payload (second part), adding padding if necessary
	payload := parts[1]
	switch len(payload) % 4 {
	case 2:
		payload += "=="
	case 3:
		payload += "="
	}

	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return "", fmt.Errorf("failed to decode JWT payload: %w", err)
	}

	var claims jwtClaims
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return "", fmt.Errorf("failed to parse JWT claims: %w", err)
	}

	if claims.OID != "" {
		return claims.OID, nil
	}
	if claims.Sub != "" {
		return claims.Sub, nil
	}

	return "", fmt.Errorf("token contains neither 'oid' nor 'sub' claim")
}
