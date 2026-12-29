package aiutils

import (
	"context"
	"net/url"
	"strconv"
)

// WalletService provides access to the DT wallet balance and transaction history.
type WalletService struct {
	client *Client
}

// TransactionParams filters and paginates wallet transaction history.
type TransactionParams struct {
	Limit        int
	After        string
	AutoPaginate bool
}

// Balance returns the current wallet balance.
func (s *WalletService) Balance(ctx context.Context) (*WalletBalance, error) {
	var result WalletBalance
	if err := s.client.do(ctx, "GET", "/v1/wallet/balance", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Transactions returns wallet transaction history. If params.AutoPaginate is
// set, it walks every page using the last transaction's CreatedAt as the
// cursor and returns the full accumulated list with HasMore set to false.
func (s *WalletService) Transactions(ctx context.Context, params *TransactionParams) (*TransactionList, error) {
	if params == nil {
		params = &TransactionParams{}
	}

	if !params.AutoPaginate {
		return s.fetchTransactions(ctx, params.Limit, params.After)
	}

	var all []Transaction
	after := params.After
	for {
		page, err := s.fetchTransactions(ctx, params.Limit, after)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Transactions...)
		if !page.HasMore || len(page.Transactions) == 0 {
			break
		}
		after = page.Transactions[len(page.Transactions)-1].CreatedAt
	}

	return &TransactionList{Transactions: all, HasMore: false}, nil
}

func (s *WalletService) fetchTransactions(ctx context.Context, limit int, after string) (*TransactionList, error) {
	query := url.Values{}
	if limit != 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if after != "" {
		query.Set("after", after)
	}

	var result TransactionList
	if err := s.client.doWithQuery(ctx, "/v1/wallet/transactions", query, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetAlertThreshold configures the low-balance alert threshold in DT.
func (s *WalletService) SetAlertThreshold(ctx context.Context, thresholdDT int) error {
	body := map[string]interface{}{"threshold_dt": thresholdDT}
	var resp map[string]interface{}
	return s.client.do(ctx, "POST", "/v1/wallet/alert-threshold", body, &resp)
}

// EstimateCost estimates the DT/USD cost of running a model with the given parameters.
func (s *WalletService) EstimateCost(ctx context.Context, model string, parameters map[string]interface{}) (*PricingEstimate, error) {
	body := map[string]interface{}{
		"model":      model,
		"parameters": parameters,
	}
	var result PricingEstimate
	if err := s.client.do(ctx, "POST", "/v1/pricing/estimate", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
