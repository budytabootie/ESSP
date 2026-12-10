package notification

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValidChannel(t *testing.T) {
	validChannels := []string{"email", "sms", "push", "webhook"}
	for _, c := range validChannels {
		t.Run(c, func(t *testing.T) {
			assert.True(t, IsValidChannel(c))
		})
	}

	invalidChannels := []string{"Email", "SMS", "PUSH", "WEBHOOK", "slack", "discord", "", "invalid"}
	for _, c := range invalidChannels {
		t.Run(c, func(t *testing.T) {
			assert.False(t, IsValidChannel(c))
		})
	}
}

func TestIsValidPriority(t *testing.T) {
	validPriorities := []string{"low", "normal", "high", ""}
	for _, p := range validPriorities {
		t.Run(p, func(t *testing.T) {
			assert.True(t, IsValidPriority(p))
		})
	}

	invalidPriorities := []string{"LOW", "NORMAL", "HIGH", "urgent", "critical", "medium"}
	for _, p := range invalidPriorities {
		t.Run(p, func(t *testing.T) {
			assert.False(t, IsValidPriority(p))
		})
	}
}

func TestSendRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     SendRequest
		wantErr bool
	}{
		{
			name: "Valid email",
			req: SendRequest{
				Channel:   "email",
				Recipient: "user@example.com",
				Subject:   "Test",
				Body:      "Test body",
			},
			wantErr: false,
		},
		{
			name: "Valid SMS",
			req: SendRequest{
				Channel:   "sms",
				Recipient: "+1234567890",
				Body:      "Test SMS",
			},
			wantErr: false,
		},
		{
			name: "Valid push",
			req: SendRequest{
				Channel:   "push",
				Recipient: "push_token_1234567890",
				Body:      "Test push",
			},
			wantErr: false,
		},
		{
			name: "Valid webhook",
			req: SendRequest{
				Channel:   "webhook",
				Recipient: "https://example.com/webhook",
				Body:      "Test webhook",
			},
			wantErr: false,
		},
		{
			name: "Invalid channel",
			req: SendRequest{
				Channel:   "slack",
				Recipient: "user@example.com",
				Body:      "Test",
			},
			wantErr: true,
		},
		{
			name: "Missing recipient",
			req: SendRequest{
				Channel: "email",
				Body:    "Test",
			},
			wantErr: true,
		},
		{
			name: "Missing body",
			req: SendRequest{
				Channel:   "email",
				Recipient: "user@example.com",
			},
			wantErr: true,
		},
		{
			name: "Invalid email format",
			req: SendRequest{
				Channel:   "email",
				Recipient: "invalid-email",
				Body:      "Test",
			},
			wantErr: true,
		},
		{
			name: "Invalid SMS format",
			req: SendRequest{
				Channel:   "sms",
				Recipient: "123",
				Body:      "Test",
			},
			wantErr: true,
		},
		{
			name: "Invalid push token",
			req: SendRequest{
				Channel:   "push",
				Recipient: "short",
				Body:      "Test",
			},
			wantErr: true,
		},
		{
			name: "Invalid webhook URL",
			req: SendRequest{
				Channel:   "webhook",
				Recipient: "not-a-url",
				Body:      "Test",
			},
			wantErr: true,
		},
		{
			name: "Invalid priority",
			req: SendRequest{
				Channel:   "email",
				Recipient: "user@example.com",
				Body:      "Test",
				Priority:  "urgent",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSendRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTemplateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     TemplateRequest
		wantErr bool
	}{
		{
			name: "Valid email template",
			req: TemplateRequest{
				TemplateID: "welcome_email",
				Name:       "Welcome Email",
				Channel:    "email",
				Subject:    "Welcome {{.name}}!",
				Body:       "Hello {{.name}}, welcome to {{.service_name}}!",
				Variables:  []string{"name", "service_name"},
			},
			wantErr: false,
		},
		{
			name: "Valid SMS template",
			req: TemplateRequest{
				TemplateID: "welcome_sms",
				Name:       "Welcome SMS",
				Channel:    "sms",
				Body:       "Welcome {{.name}}!",
				Variables:  []string{"name"},
			},
			wantErr: false,
		},
		{
			name: "Missing template ID",
			req: TemplateRequest{
				Name:    "Welcome Email",
				Channel: "email",
				Body:    "Hello!",
			},
			wantErr: true,
		},
		{
			name: "Missing name",
			req: TemplateRequest{
				TemplateID: "welcome_email",
				Channel:    "email",
				Body:       "Hello!",
			},
			wantErr: true,
		},
		{
			name: "Missing body",
			req: TemplateRequest{
				TemplateID: "welcome_email",
				Name:       "Welcome Email",
				Channel:    "email",
			},
			wantErr: true,
		},
		{
			name: "Invalid channel",
			req: TemplateRequest{
				TemplateID: "welcome_email",
				Name:       "Welcome Email",
				Channel:    "slack",
				Body:       "Hello!",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTemplateRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Helper validation functions
func validateSendRequest(req SendRequest) error {
	if !IsValidChannel(req.Channel) {
		return &validationError{"invalid channel"}
	}
	if req.Recipient == "" {
		return &validationError{"missing recipient"}
	}
	if req.Body == "" {
		return &validationError{"missing body"}
	}
	if !IsValidPriority(req.Priority) {
		return &validationError{"invalid priority"}
	}

	// Validate recipient format based on channel
	switch req.Channel {
	case "email":
		if !isValidEmail(req.Recipient) {
			return &validationError{"invalid email format"}
		}
	case "sms":
		if len(req.Recipient) < 10 {
			return &validationError{"invalid phone number"}
		}
	case "push":
		if len(req.Recipient) < 10 {
			return &validationError{"invalid push token"}
		}
	case "webhook":
		if !isValidURL(req.Recipient) {
			return &validationError{"invalid webhook URL"}
		}
	}
	return nil
}

func validateTemplateRequest(req TemplateRequest) error {
	if req.TemplateID == "" {
		return &validationError{"missing template_id"}
	}
	if req.Name == "" {
		return &validationError{"missing name"}
	}
	if req.Body == "" {
		return &validationError{"missing body"}
	}
	if !IsValidChannel(req.Channel) {
		return &validationError{"invalid channel"}
	}
	return nil
}

func isValidEmail(email string) bool {
	if len(email) < 3 {
		return false
	}
	atIndex := -1
	for i := 0; i < len(email); i++ {
		if email[i] == '@' {
			atIndex = i
			break
		}
	}
	if atIndex <= 0 || atIndex >= len(email)-1 {
		return false
	}
	// Check for dot after @
	for i := atIndex + 1; i < len(email); i++ {
		if email[i] == '.' {
			return true
		}
	}
	return false
}

func isValidURL(url string) bool {
	return len(url) >= 7 && (url[:7] == "http://" || url[:8] == "https://")
}

type testValidationError struct {
	msg string
}

func (e *testValidationError) Error() string {
	return e.msg
}

// ponytail: basic validation tests. Add integration tests with real DB when testcontainers available.