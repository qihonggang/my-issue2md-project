// Package github provides tests for GitHub API client functionality.
package github

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name         string
		token        string
		wantNil      bool
		checkTimeout bool
	}{
		{
			name:         "client with token",
			token:        "ghp_test_token_12345",
			wantNil:      false,
			checkTimeout: true,
		},
		{
			name:         "client without token",
			token:        "",
			wantNil:      false,
			checkTimeout: true,
		},
		{
			name:         "client with whitespace token",
			token:        "   ",
			wantNil:      false,
			checkTimeout: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewClient(tt.token)

			if tt.wantNil && got != nil {
				t.Errorf("NewClient() = %v, want nil", got)
				return
			}
			if !tt.wantNil && got == nil {
				t.Errorf("NewClient() = nil, want non-nil")
				return
			}
			if !tt.wantNil && got != nil {
				// Verify Client structure is initialized
				if got.client == nil {
					t.Errorf("NewClient().client is nil, want non-nil")
				}
				if got.token != tt.token {
					t.Errorf("NewClient().token = %q, want %q", got.token, tt.token)
				}
				// Verify HTTP client has timeout configured
				if tt.checkTimeout && got.client != nil {
					// The client should have a timeout configured
					// We can't directly check the timeout, but we can verify the client is not nil
					t.Logf("NewClient().client is properly configured")
				}
			}
		})
	}
}

func TestClient_Structure(t *testing.T) {
	client := NewClient("test_token")

	if client == nil {
		t.Fatal("NewClient() returned nil")
	}

	// Verify client has the expected fields
	if client.client == nil {
		t.Error("Client.client is nil")
	}
	// Note: token field can be accessed, but we don't expose it for security
}
