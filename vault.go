package aiutils

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// VaultService provides access to the DT-backed file vault subscription.
type VaultService struct {
	client *Client
}

// validVaultTiers are the purchasable vault tier names, matching the gateway's
// ck_developer_vaults_tier CHECK constraint and the vaults.TIERS catalog.
var validVaultTiers = map[string]struct{}{
	"vault_15":  {},
	"vault_50":  {},
	"vault_500": {},
}

func validateVaultTier(tier string) error {
	if _, ok := validVaultTiers[strings.TrimSpace(tier)]; !ok {
		return fmt.Errorf(
			"aiutils: unknown vault tier %q; valid tiers are vault_15, vault_50, vault_500",
			tier,
		)
	}
	return nil
}

// Tiers lists the purchasable vault tiers and their prices.
func (s *VaultService) Tiers(ctx context.Context) ([]map[string]interface{}, error) {
	var wrapper struct {
		Tiers []map[string]interface{} `json:"tiers"`
	}
	if err := s.client.do(ctx, "GET", "/v1/vault/tiers", nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Tiers, nil
}

// Get returns this account's vault, or (nil, nil) when there is none.
func (s *VaultService) Get(ctx context.Context) (*Vault, error) {
	var wrapper struct {
		Vault *Vault `json:"vault"`
	}
	if err := s.client.do(ctx, "GET", "/v1/vault", nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Vault, nil
}

// Subscribe starts a vault subscription on the given tier.
func (s *VaultService) Subscribe(ctx context.Context, tier string) (*Vault, error) {
	if err := validateVaultTier(tier); err != nil {
		return nil, err
	}
	body := map[string]interface{}{"tier": tier}
	var result Vault
	if err := s.client.do(ctx, "POST", "/v1/vault", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ChangeTier moves the account to a different vault tier. Upgrades are prorated
// and charged; downgrades never delete files.
func (s *VaultService) ChangeTier(ctx context.Context, tier string) (*Vault, error) {
	if err := validateVaultTier(tier); err != nil {
		return nil, err
	}
	body := map[string]interface{}{"tier": tier}
	var result Vault
	if err := s.client.do(ctx, "PATCH", "/v1/vault", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Cancel stops the vault subscription from renewing. Files are never deleted.
func (s *VaultService) Cancel(ctx context.Context) error {
	return s.client.do(ctx, "DELETE", "/v1/vault", nil, nil)
}

// Resume undoes a cancellation that has not taken effect yet.
func (s *VaultService) Resume(ctx context.Context) (*Vault, error) {
	var result Vault
	if err := s.client.do(ctx, "POST", "/v1/vault/resume", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Charges returns the DT movements against this account's vault — the billing
// audit trail — newest first. Pass limit as 0 for the server default of 50.
func (s *VaultService) Charges(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	query := url.Values{}
	if limit != 0 {
		query.Set("limit", strconv.Itoa(limit))
	}

	var wrapper struct {
		Charges []map[string]interface{} `json:"charges"`
	}
	if err := s.client.doWithQuery(ctx, "/v1/vault/charges", query, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Charges, nil
}
