package client

import (
	"fmt"
	"net/http"

	"github.com/prolific-oss/cli/model"
)

// GetHooks will return the subscriptions to event types for current user.
func (c *Client) GetHooks(workspaceID string, enabled bool, limit, offset int) (*ListHooksResponse, error) {
	var response ListHooksResponse

	url := fmt.Sprintf(
		"/api/v1/hooks/subscriptions?workspace_id=%s&is_enabled=%v&limit=%v&offset=%v",
		workspaceID,
		enabled,
		limit,
		offset,
	)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetHookEventTypes will return all of the event types you can subscribe a
// hook for.
func (c *Client) GetHookEventTypes() (*ListHookEventTypesResponse, error) {
	var response ListHookEventTypesResponse

	url := "/api/v1/hooks/event-types/"
	if _, err := c.ExecuteBuilder().Get(url, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetHookSecrets will return the secrets for a Workspace
func (c *Client) GetHookSecrets(workspaceID string) (*ListSecretsResponse, error) {
	var response ListSecretsResponse

	url := fmt.Sprintf("/api/v1/hooks/secrets/?workspace_id=%s", workspaceID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateHookSecret will create (or replace) a secret for a Workspace.
func (c *Client) CreateHookSecret(payload CreateSecretPayload) (*model.Secret, error) {
	var response model.Secret

	const url = "/api/v1/hooks/secrets/"
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetEvents will return events created for a subscription
func (c *Client) GetEvents(subscriptionID string, limit, offset int) (*ListHookEventsResponse, error) {
	var response ListHookEventsResponse

	url := fmt.Sprintf("/api/v1/hooks/subscriptions/%s/events/?limit=%v&offset=%v", subscriptionID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateHookSubscription will create a new hook subscription for a workspace.
// It returns the hook, the X-Hook-Secret header value needed to confirm the subscription, and any error.
func (c *Client) CreateHookSubscription(payload CreateHookPayload) (*model.Hook, string, error) {
	var response model.Hook

	url := "/api/v1/hooks/subscriptions/"
	httpResponse, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, "", err
	}

	secret := httpResponse.Header.Get("X-Hook-Secret")
	return &response, secret, nil
}

// ConfirmHookSubscription confirms a webhook subscription using the secret
// returned in the X-Hook-Secret header when the subscription was created.
func (c *Client) ConfirmHookSubscription(subscriptionID, secret string) (*model.Hook, error) {
	var response model.Hook

	payload := struct {
		Secret string `json:"secret"`
	}{
		Secret: secret,
	}

	url := fmt.Sprintf("/api/v1/hooks/subscriptions/%s/", subscriptionID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Status(http.StatusOK).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// UpdateHookSubscription updates an existing webhook subscription.
func (c *Client) UpdateHookSubscription(subscriptionID string, payload UpdateHookPayload) (*model.Hook, error) {
	var response model.Hook

	url := fmt.Sprintf("/api/v1/hooks/subscriptions/%s/", subscriptionID)
	_, err := c.ExecuteBuilder().
		PatchRequest(url).
		Body(payload).
		Status(http.StatusOK).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DeleteHookSubscription deletes a hook subscription by ID.
func (c *Client) DeleteHookSubscription(subscriptionID string) error {
	url := fmt.Sprintf("/api/v1/hooks/subscriptions/%s/", subscriptionID)
	_, err := c.ExecuteBuilder().
		DeleteRequest(url).
		Status(http.StatusNoContent).
		Execute()
	if err != nil {
		return err
	}

	return nil
}
