package client

import "fmt"

// GetCampaigns will return you a list of Campaign objects.
func (c *Client) GetCampaigns(workspaceID string, limit, offset int) (*ListCampaignsResponse, error) {
	var response ListCampaignsResponse

	url := fmt.Sprintf("/api/v1/campaigns/?workspace_id=%s&limit=%v&offset=%v", workspaceID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}
