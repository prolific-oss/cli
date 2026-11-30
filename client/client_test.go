package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prolific-oss/cli/version"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testWorkspaceID is the workspace ID the request-shape tests send.
const testWorkspaceID = "ws-id"

func TestExecuteTruncatesOversizedErrorDetail(t *testing.T) {
	oversizedDetail := strings.Repeat("x", maxErrorDetailLen*3)

	tests := []struct {
		name          string
		statusCode    int
		body          string
		wantTruncated bool
	}{
		{
			name:          "JSONAPIError with oversized detail is truncated and hints at debug mode",
			statusCode:    http.StatusBadRequest,
			body:          fmt.Sprintf(`{"error":{"status":400,"title":"Bad Request","detail":%q}}`, oversizedDetail),
			wantTruncated: true,
		},
		{
			name:          "JSONAPIError with small detail is unchanged",
			statusCode:    http.StatusBadRequest,
			body:          `{"error":{"status":400,"title":"Bad Request","detail":"study ID is invalid"}}`,
			wantTruncated: false,
		},
		{
			name:          "SimpleAPIError with oversized detail is truncated and hints at debug mode",
			statusCode:    http.StatusBadRequest,
			body:          fmt.Sprintf(`{"message":"Bad Request","detail":%q}`, oversizedDetail),
			wantTruncated: true,
		},
		{
			name:          "SimpleAPIError with small detail is unchanged",
			statusCode:    http.StatusBadRequest,
			body:          `{"message":"Bad Request","detail":"study not found"}`,
			wantTruncated: false,
		},
		{
			name:          "unrecognized error body is truncated and hints at debug mode",
			statusCode:    http.StatusInternalServerError,
			body:          strings.Repeat("y", maxErrorDetailLen*3),
			wantTruncated: true,
		},
		{
			name:          "small unrecognized error body is unchanged",
			statusCode:    http.StatusInternalServerError,
			body:          "internal server error",
			wantTruncated: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}

			_, err := c.Execute(http.MethodGet, "/", nil, nil)
			if err == nil {
				t.Fatalf("expected an error, got nil")
			}

			if tt.wantTruncated {
				if !strings.Contains(err.Error(), "PROLIFIC_DEBUG=1") {
					t.Fatalf("expected truncated error to mention PROLIFIC_DEBUG=1, got: %q", err.Error())
				}
				if len(err.Error()) >= len(tt.body) {
					t.Fatalf("expected error message to be shorter than the oversized body (%d bytes), got %d bytes", len(tt.body), len(err.Error()))
				}
			} else {
				if strings.Contains(err.Error(), "PROLIFIC_DEBUG=1") {
					t.Fatalf("expected small error not to be truncated, got: %q", err.Error())
				}
			}
		})
	}
}

func TestExecutePreservesHTTPStatusOnAPIErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "nested API error",
			body: `{"error":{"status":403,"title":"Forbidden","detail":"feature unavailable"}}`,
		},
		{
			name: "simple API error",
			body: `{"message":"Forbidden","detail":"feature unavailable"}`,
		},
		{
			name: "unrecognized API error",
			body: "forbidden",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}
			_, err := c.Execute(http.MethodGet, "/", nil, nil)

			if !IsHTTPStatusError(err, http.StatusForbidden) {
				t.Fatalf("expected error to retain status 403, got %T: %v", err, err)
			}
			if IsHTTPStatusError(err, http.StatusNotFound) {
				t.Fatalf("did not expect error to match status 404: %v", err)
			}
		})
	}
}

// TestTruncateErrorDetailMultiByteRuneCount guards against comparing byte length to a rune-based cap.
func TestTruncateErrorDetailMultiByteRuneCount(t *testing.T) {
	// 300 runes of a 3-byte CJK character: 900 bytes, but only 300 runes.
	s := strings.Repeat("世", 300)

	got := truncateErrorDetail(s)

	if got != s {
		t.Fatalf("expected a string under the rune cap to be returned unchanged, got: %q", got)
	}
}

// TestUnrecognizedAPIErrorBodyRemainsIntactAfterTruncation guards the INVALID_BATCH_ITEMS path's json.Unmarshal of Body.
func TestUnrecognizedAPIErrorBodyRemainsIntactAfterTruncation(t *testing.T) {
	issue := struct {
		Page    int    `json:"page"`
		Row     int    `json:"row"`
		Column  int    `json:"column"`
		Item    int    `json:"item"`
		Type    string `json:"type"`
		Message string `json:"message"`
	}{Message: strings.Repeat("z", maxErrorDetailLen*3)}

	payload := struct {
		Type   string        `json:"type"`
		Issues []interface{} `json:"issues"`
	}{Type: "INVALID_BATCH_ITEMS", Issues: []interface{}{issue}}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(body)
	}))
	defer server.Close()

	c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}

	_, execErr := c.Execute(http.MethodGet, "/", nil, nil)
	if execErr == nil {
		t.Fatalf("expected an error, got nil")
	}

	var apiErr *UnrecognizedAPIError
	if !errors.As(execErr, &apiErr) {
		t.Fatalf("expected *UnrecognizedAPIError, got %T: %v", execErr, execErr)
	}

	if !bytes.Equal(apiErr.Body, body) {
		t.Fatalf("UnrecognizedAPIError.Body was mutated/truncated: got %d bytes, want %d bytes", len(apiErr.Body), len(body))
	}

	got := formatBatchErrorBody(apiErr.Body)
	if !strings.Contains(got, issue.Message) {
		t.Fatalf("formatBatchErrorBody lost the full untruncated message; got %d chars, want to contain %d-char message", len(got), len(issue.Message))
	}

	if !strings.Contains(apiErr.Error(), "PROLIFIC_DEBUG=1") {
		t.Fatalf("expected Error() to be truncated with a debug hint, got: %q", apiErr.Error())
	}
}

func TestComposeUserAgent(t *testing.T) {
	knownVars := []string{"CLAUDECODE", "ANTIGRAVITY_AGENT", "AI_AGENT", "LLM_AGENT"}

	tests := []struct {
		name     string
		skill    string
		agentEnv map[string]string
		want     string
	}{
		{
			name:  "no skill, no agent",
			skill: "",
			want:  "prolific-oss/cli/" + version.Get(),
		},
		{
			name:  "skill only",
			skill: "cli-command-create",
			want:  "prolific-oss/cli/" + version.Get() + " skill/cli-command-create",
		},
		{
			name:     "agent and skill together",
			skill:    "cli-command-create",
			agentEnv: map[string]string{"CLAUDECODE": "1"},
			want:     "prolific-oss/cli/" + version.Get() + " agent/claude-code skill/cli-command-create",
		},
		{
			name:  "invalid skill (control characters) is dropped",
			skill: "bad\nvalue",
			want:  "prolific-oss/cli/" + version.Get(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range knownVars {
				t.Setenv(k, "") // isolate from ambient agent env vars
			}
			for k, v := range tt.agentEnv {
				t.Setenv(k, v)
			}

			if got := ComposeUserAgent(tt.skill); got != tt.want {
				t.Fatalf("ComposeUserAgent(%q) = %q, want %q", tt.skill, got, tt.want)
			}
		})
	}
}

func TestExecuteSetsSkillInUserAgent(t *testing.T) {
	// Isolate from ambient agent env vars (this shell has AI_AGENT set).
	for _, k := range []string{"CLAUDECODE", "ANTIGRAVITY_AGENT", "AI_AGENT", "LLM_AGENT"} {
		t.Setenv(k, "")
	}

	var gotUserAgent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserAgent = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := Client{
		Client:  server.Client(),
		BaseURL: server.URL,
		Token:   "test-token",
		Skill:   "cli-command-create",
	}

	if _, err := c.Execute(http.MethodGet, "/studies", nil, nil); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if want := "prolific-oss/cli/" + version.Get() + " skill/cli-command-create"; gotUserAgent != want {
		t.Fatalf("User-Agent = %q, want %q", gotUserAgent, want)
	}
}

func TestExecuteSetsAgentInUserAgent(t *testing.T) {
	// Isolate from ambient agent env vars (this shell has AI_AGENT set).
	for _, k := range []string{"CLAUDECODE", "ANTIGRAVITY_AGENT", "AI_AGENT", "LLM_AGENT"} {
		t.Setenv(k, "")
	}
	t.Setenv("CLAUDECODE", "1")

	var gotUserAgent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserAgent = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := Client{
		Client:  server.Client(),
		BaseURL: server.URL,
		Token:   "test-token",
	}

	if _, err := c.Execute(http.MethodGet, "/studies", nil, nil); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if want := "prolific-oss/cli/" + version.Get() + " agent/claude-code"; gotUserAgent != want {
		t.Fatalf("User-Agent = %q, want %q", gotUserAgent, want)
	}
}

func TestExecuteSetsProlificClientHeader(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			var headers http.Header
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				headers = r.Header.Clone()
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()
			c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token", Skill: "cli-command-create"}

			_, err := c.Execute(method, "/studies/", nil, nil)
			require.NoError(t, err)
			assert.Equal(t, []string{"prolific-cli/" + version.Get()}, headers.Values("X-Prolific-Client"))
			assert.Equal(t, ComposeUserAgent(c.Skill), headers.Get("User-Agent"))
			assert.Equal(t, "Token test-token", headers.Get("Authorization"))
			assert.Equal(t, "application/json", headers.Get("Content-Type"))
		})
	}
}
