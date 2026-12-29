package aiutils

import "context"

// ReferralService provides access to the referrals API.
type ReferralService struct {
	client *Client
}

// Status returns the developer's current referral status.
func (s *ReferralService) Status(ctx context.Context) (*ReferralStatus, error) {
	var result ReferralStatus
	if err := s.client.do(ctx, "GET", "/v1/referrals", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Enroll enrolls the developer in the referral program.
func (s *ReferralService) Enroll(ctx context.Context) (*ReferralEnrollResult, error) {
	var result ReferralEnrollResult
	if err := s.client.do(ctx, "POST", "/v1/referrals/enroll", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Claim redeems a referral code for the developer.
func (s *ReferralService) Claim(ctx context.Context, referralCode string) (*ReferralClaimResult, error) {
	body := map[string]interface{}{"referral_code": referralCode}

	var result ReferralClaimResult
	if err := s.client.do(ctx, "POST", "/v1/referrals/claim", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
