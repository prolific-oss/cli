package client

import (
	"fmt"
	"net/http"
)

// CreateCredentialPool creates a new credential pool with the provided credentials.
// credentials should be a comma-separated string with newlines between entries.
func (c *Client) CreateCredentialPool(credentials string, workspaceID string) (*CredentialPoolResponse, error) {
	var response CredentialPoolResponse

	payload := CredentialPoolPayload{
		Credentials: credentials,
		WorkspaceID: workspaceID,
	}

	endpointURL := "/api/v1/credentials/"
	_, err := c.ExecuteBuilder().
		PostRequest(endpointURL).
		Body(payload).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// UpdateCredentialPool updates an existing credential pool with new credentials.
// credentials should be a comma-separated string with newlines between entries.
func (c *Client) UpdateCredentialPool(credentialPoolID string, credentials string) (*CredentialPoolResponse, error) {
	var response CredentialPoolResponse

	payload := UpdateCredentialPoolPayload{
		Credentials: credentials,
	}

	endpointURL := fmt.Sprintf("/api/v1/credentials/%s/", credentialPoolID)
	_, err := c.ExecuteBuilder().
		PatchRequest(endpointURL).
		Body(payload).
		Status(http.StatusOK).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ListCredentialPools retrieves a list of credential pools for a specific workspace.
func (c *Client) ListCredentialPools(workspaceID string) (*ListCredentialPoolsResponse, error) {
	var response ListCredentialPoolsResponse

	endpointURL := fmt.Sprintf("/api/v1/credentials/?workspace_id=%s", workspaceID)
	_, err := c.ExecuteBuilder().Get(endpointURL, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}
