// Package parser provides tests for URL parsing functionality.
package parser

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    *ParsedURL
		wantErr bool
		errType error
	}{
		{
			name: "valid issue URL",
			url:  "https://github.com/golang/go/issues/12345",
			want: &ParsedURL{
				BaseURL: "https://github.com/golang/go/issues/12345",
				Owner:   "golang",
				Repo:    "go",
				Type:    ResourceTypeIssue,
				Number:  12345,
			},
			wantErr: false,
		},
		{
			name: "valid pull request URL with 'pull' path",
			url:  "https://github.com/golang/go/pull/67890",
			want: &ParsedURL{
				BaseURL: "https://github.com/golang/go/pull/67890",
				Owner:   "golang",
				Repo:    "go",
				Type:    ResourceTypePullRequest,
				Number:  67890,
			},
			wantErr: false,
		},
		{
			name: "valid pull request URL with 'pulls' path",
			url:  "https://github.com/owner/repo/pulls/42",
			want: &ParsedURL{
				BaseURL: "https://github.com/owner/repo/pulls/42",
				Owner:   "owner",
				Repo:    "repo",
				Type:    ResourceTypePullRequest,
				Number:  42,
			},
			wantErr: false,
		},
		{
			name: "valid discussion URL",
			url:  "https://github.com/community/discussions/1234",
			want: &ParsedURL{
				BaseURL: "https://github.com/community/discussions/1234",
				Owner:   "community",
				Repo:    "discussions",
				Type:    ResourceTypeDiscussion,
				Number:  1234,
			},
			wantErr: false,
		},
		{
			name:    "invalid URL - not github.com",
			url:     "https://example.com/owner/repo/issues/123",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name:    "invalid URL - missing number",
			url:     "https://github.com/owner/repo/issues",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name:    "invalid URL - non-numeric number",
			url:     "https://github.com/owner/repo/issues/abc",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name:    "unsupported URL type - repo homepage",
			url:     "https://github.com/owner/repo",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name:    "unsupported URL type - actions tab",
			url:     "https://github.com/owner/repo/actions",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name:    "invalid URL - malformed",
			url:     "not-a-url",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name:    "invalid URL - empty string",
			url:     "",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
		{
			name: "valid issue URL with www subdomain",
			url:  "https://www.github.com/owner/repo/issues/1",
			want: &ParsedURL{
				BaseURL: "https://www.github.com/owner/repo/issues/1",
				Owner:   "owner",
				Repo:    "repo",
				Type:    ResourceTypeIssue,
				Number:  1,
			},
			wantErr: false,
		},
		{
			name:    "unsupported URL type - wiki",
			url:     "https://github.com/owner/repo/wiki",
			want:    nil,
			wantErr: true,
			errType: &InvalidURLError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errType != nil {
				var target *InvalidURLError
				if !errors.As(err, &target) {
					t.Errorf("ParseURL() error type = %T, want %T", err, tt.errType)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseURL() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestResourceType_String(t *testing.T) {
	tests := []struct {
		name string
		t    ResourceType
		want string
	}{
		{
			name: "Issue type",
			t:    ResourceTypeIssue,
			want: "issue",
		},
		{
			name: "Pull Request type",
			t:    ResourceTypePullRequest,
			want: "pull",
		},
		{
			name: "Discussion type",
			t:    ResourceTypeDiscussion,
			want: "discussion",
		},
		{
			name: "Unknown type",
			t:    ResourceTypeUnknown,
			want: "unknown",
		},
		{
			name: "Invalid type (999)",
			t:    ResourceType(999),
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.t.String(); got != tt.want {
				t.Errorf("ResourceType.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
