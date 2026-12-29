package aiutils

import "context"

// ToolService provides access to the tools API.
type ToolService struct {
	client *Client
}

// Genres lists all tool genres available on the platform.
func (s *ToolService) Genres(ctx context.Context) ([]ToolGenre, error) {
	var wrapper struct {
		Genres []ToolGenre `json:"genres"`
	}
	if err := s.client.do(ctx, "GET", "/v1/tools/genres", nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Genres, nil
}

// Execute runs a tool by slug with the given inputs.
func (s *ToolService) Execute(ctx context.Context, toolSlug string, inputs map[string]interface{}) (*ToolExecutionResult, error) {
	if inputs == nil {
		inputs = map[string]interface{}{}
	}
	body := map[string]interface{}{"inputs": inputs}

	var result ToolExecutionResult
	if err := s.client.do(ctx, "POST", "/v1/tools/"+toolSlug+"/execute", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
