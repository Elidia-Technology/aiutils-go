package aiutils

import (
	"context"
	"fmt"
)

// BillingService provides access to DT top-up packs and checkout/invoicing.
type BillingService struct {
	client *Client
}

// ListPacks returns the available DT top-up packs.
func (s *BillingService) ListPacks(ctx context.Context) ([]BillingPack, error) {
	var result PackListResponse
	if err := s.client.do(ctx, "GET", "/v1/billing/packs", nil, &result); err != nil {
		return nil, err
	}
	return result.Packs, nil
}

// Checkout starts a checkout session for the given pack.
func (s *BillingService) Checkout(ctx context.Context, packSlug string) (*CheckoutResponse, error) {
	body := map[string]interface{}{"pack_slug": packSlug}
	var result CheckoutResponse
	if err := s.client.do(ctx, "POST", "/v1/billing/checkout", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ReconcileCheckouts re-verifies the caller's recent pending checkout orders
// (last 7 days), recovering a payment whose modal callback never ran or whose
// webhook was lost. Idempotent and safe to call repeatedly; no body required.
func (s *BillingService) ReconcileCheckouts(ctx context.Context) (*ReconcileResult, error) {
	var result ReconcileResult
	if err := s.client.do(ctx, "POST", "/v1/billing/checkout/reconcile", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetInvoice downloads the PDF invoice for a transaction.
func (s *BillingService) GetInvoice(ctx context.Context, transactionID string) ([]byte, error) {
	return s.client.doRaw(ctx, "GET", fmt.Sprintf("/v1/billing/invoice/%s", transactionID))
}
