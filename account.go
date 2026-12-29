package aiutils

import (
	"context"
	"net/url"
	"strconv"
)

// AccountService provides access to the authenticated account's identity,
// audit trail, and notifications.
type AccountService struct {
	client *Client
}

// Me returns the identity of the account that owns this API key.
func (s *AccountService) Me(ctx context.Context) (*Account, error) {
	var result Account
	if err := s.client.do(ctx, "GET", "/v1/account", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Profile returns the mirrored portal profile for the signed-in account.
func (s *AccountService) Profile(ctx context.Context) (*AccountProfile, error) {
	var result AccountProfile
	if err := s.client.do(ctx, "GET", "/v1/account/profile", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Audit returns this account's audit trail — state changes with access, money,
// data or recovery consequences, newest first. Entries are returned raw so a
// caller can evolve with the trail without re-releasing the SDK.
func (s *AccountService) Audit(ctx context.Context, params *AuditParams) ([]map[string]interface{}, error) {
	if params == nil {
		params = &AuditParams{}
	}
	query := url.Values{}
	if params.Limit != 0 {
		query.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.ResourceType != "" {
		query.Set("resource_type", params.ResourceType)
	}
	if params.Action != "" {
		query.Set("action", params.Action)
	}

	var wrapper struct {
		Entries []map[string]interface{} `json:"entries"`
	}
	if err := s.client.doWithQuery(ctx, "/v1/audit", query, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Entries, nil
}

// Notifications returns this account's notifications, newest first. Pass
// unreadOnly to see only the unread ones; pass limit as 0 for the server
// default of 50.
func (s *AccountService) Notifications(ctx context.Context, unreadOnly bool, limit int) (*NotificationList, error) {
	query := url.Values{}
	if unreadOnly {
		query.Set("unread_only", "true")
	}
	if limit != 0 {
		query.Set("limit", strconv.Itoa(limit))
	}

	var result NotificationList
	if err := s.client.doWithQuery(ctx, "/v1/notifications", query, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkNotificationsRead marks one notification read when notificationID is
// given, or all of them when it is empty, and returns how many were updated.
func (s *AccountService) MarkNotificationsRead(ctx context.Context, notificationID string) (int, error) {
	body := map[string]interface{}{}
	if notificationID != "" {
		body["notification_id"] = notificationID
	}
	var result struct {
		Marked int `json:"marked"`
	}
	if err := s.client.do(ctx, "POST", "/v1/notifications/read", body, &result); err != nil {
		return 0, err
	}
	return result.Marked, nil
}

// DisplayLabel returns a human-readable label for this account: the display
// name when one is set, otherwise "Account <first 8 characters of the id>".
func (s *AccountService) DisplayLabel(ctx context.Context) (string, error) {
	account, err := s.Me(ctx)
	if err != nil {
		return "", err
	}
	if account.DisplayName != nil && *account.DisplayName != "" {
		return *account.DisplayName, nil
	}
	if account.ID == "" {
		return "Account", nil
	}
	prefix := account.ID
	if len(prefix) > 8 {
		prefix = prefix[:8]
	}
	return "Account " + prefix, nil
}
