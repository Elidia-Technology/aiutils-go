package aiutils

import "context"

// AudioService provides access to the audio transcription API.
type AudioService struct {
	client *Client
}

// Transcribe converts speech to text using a FAL speech-to-text model.
//
// The gateway accepts an audio URL — a public https URL or a data URI — never
// a local file path. The request bills developer DT from the real vendor cost;
// a failed transcription is never billed. Optional language and prompt hints
// steer the transcription.
func (s *AudioService) Transcribe(ctx context.Context, req TranscriptionRequest) (*TranscriptionResponse, error) {
	var result TranscriptionResponse
	if err := s.client.do(ctx, "POST", "/v1/audio/transcriptions", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
