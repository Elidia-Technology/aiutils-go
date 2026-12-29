package aiutils

import "context"

// TeamService provides access to the teams API.
type TeamService struct {
	client *Client
}

// Create creates a new team owned by the calling developer.
func (s *TeamService) Create(ctx context.Context, name string) (*Team, error) {
	body := map[string]interface{}{"name": name}

	var result Team
	if err := s.client.do(ctx, "POST", "/v1/teams", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List returns all teams the developer belongs to.
func (s *TeamService) List(ctx context.Context) ([]Team, error) {
	var wrapper struct {
		Teams []Team `json:"teams"`
	}
	if err := s.client.do(ctx, "GET", "/v1/teams", nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Teams, nil
}

// Get fetches a single team by ID.
func (s *TeamService) Get(ctx context.Context, teamID string) (*Team, error) {
	var result Team
	if err := s.client.do(ctx, "GET", "/v1/teams/"+teamID, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddMember adds a developer to a team with the given role (defaults to "member").
func (s *TeamService) AddMember(ctx context.Context, teamID string, developerID string, role string) error {
	if role == "" {
		role = "member"
	}
	body := map[string]interface{}{"developer_id": developerID, "role": role}

	var resp map[string]interface{}
	return s.client.do(ctx, "POST", "/v1/teams/"+teamID+"/members", body, &resp)
}

// RemoveMember removes a developer from a team.
func (s *TeamService) RemoveMember(ctx context.Context, teamID string, developerID string) error {
	return s.client.do(ctx, "DELETE", "/v1/teams/"+teamID+"/members/"+developerID, nil, nil)
}

// AssignKey assigns an existing API key to a team.
func (s *TeamService) AssignKey(ctx context.Context, keyID string, teamID string) error {
	body := map[string]interface{}{"key_id": keyID, "team_id": teamID}

	var resp map[string]interface{}
	return s.client.do(ctx, "POST", "/v1/teams/assign-key", body, &resp)
}

// ListKeys lists the API keys assigned to a team.
func (s *TeamService) ListKeys(ctx context.Context, teamID string) ([]TeamKey, error) {
	var wrapper struct {
		Keys []TeamKey `json:"keys"`
	}
	if err := s.client.do(ctx, "GET", "/v1/teams/"+teamID+"/keys", nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Keys, nil
}
