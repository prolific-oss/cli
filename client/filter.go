package client

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/prolific-oss/cli/model"
)

// GetFilters retrieves the filter catalogue. workspaceID is optional and
// scopes the catalogue to the filters available in that workspace, which also
// trims the payload the API returns. The endpoint does not paginate, so the
// whole catalogue comes back in one response.
func (c *Client) GetFilters(workspaceID string) (*ListFiltersResponse, error) {
	var response ListFiltersResponse

	requestURL := "/api/v1/filters/"
	if workspaceID != "" {
		params := url.Values{paramWorkspaceID: {workspaceID}}
		requestURL += "?" + params.Encode()
	}
	if _, err := c.ExecuteBuilder().Get(requestURL, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetFilterRuleTree retrieves the server's composite filter constraints.
// An empty workspaceID requests the default rules rather than workspace-specific rules.
func (c *Client) GetFilterRuleTree(workspaceID string) (*FilterRuleTreeResponse, error) {
	var response FilterRuleTreeResponse
	requestURL := "/api/v1/filters/rule-tree/"
	if workspaceID != "" {
		params := url.Values{paramWorkspaceID: {workspaceID}}
		requestURL += "?" + params.Encode()
	}
	if _, err := c.ExecuteBuilder().Get(requestURL, &response); err != nil {
		return nil, err
	}
	if len(response.RuleTree) == 0 {
		return nil, fmt.Errorf("filter rule tree response is missing or empty")
	}
	return &response, nil
}

// SearchFilters searches the filter catalogue by keyword. Results are returned
// in ranked order with highlight offsets and a preview of matching choices.
// workspaceID is optional and scopes the catalogue to filters accessible in
// that workspace.
func (c *Client) SearchFilters(query, workspaceID string, limit, offset int) (*SearchFiltersResponse, error) {
	var response SearchFiltersResponse

	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	if workspaceID != "" {
		params.Set(paramWorkspaceID, workspaceID)
	}

	requestURL := "/api/v1/filters/search/?" + params.Encode()
	if _, err := c.ExecuteBuilder().Get(requestURL, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// filterChoicesURL builds the path for a filter's choices endpoints. The
// filter ID comes from the user, so it is escaped rather than interpolated.
func filterChoicesURL(filterID, suffix string, params url.Values) string {
	requestURL := "/api/v1/filters/" + url.PathEscape(filterID) + "/choices/" + suffix
	if encoded := params.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}
	return requestURL
}

// GetFilterChoices retrieves a filter's choices, in the order the API returns
// them. workspaceID is optional and scopes the lookup to that workspace; a
// filter absent from the workspace's catalogue returns a 404, as does one
// that does not exist at all.
func (c *Client) GetFilterChoices(filterID, workspaceID string, limit, offset int) (*ListFilterChoicesResponse, error) {
	var response ListFilterChoicesResponse

	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	if workspaceID != "" {
		params.Set(paramWorkspaceID, workspaceID)
	}

	if _, err := c.ExecuteBuilder().Get(filterChoicesURL(filterID, "", params), &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// SearchFilterChoices searches a filter's choices by keyword, returning them
// in relevance order with highlight offsets.
func (c *Client) SearchFilterChoices(filterID, query, workspaceID string, limit, offset int) (*SearchFilterChoicesResponse, error) {
	var response SearchFilterChoicesResponse

	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	if workspaceID != "" {
		params.Set(paramWorkspaceID, workspaceID)
	}

	if _, err := c.ExecuteBuilder().Get(filterChoicesURL(filterID, "search/", params), &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetFilterBreakdown returns eligible participant counts for a set of base
// filters, split by the values of a single breakdown filter.
func (c *Client) GetFilterBreakdown(payload FilterBreakdownPayload) (*FilterBreakdownResponse, error) {
	var response FilterBreakdownResponse

	const url = "/api/v1/eligibility-count/filter-breakdown/"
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

// GetFilterSets will return the filter sets in a workspace
func (c *Client) GetFilterSets(workspaceID string, limit, offset int) (*ListFilterSetsResponse, error) {
	var response ListFilterSetsResponse

	url := fmt.Sprintf("/api/v1/filter-sets/?workspace_id=%s&limit=%v&offset=%v", workspaceID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetFilterSet will return the filter set for the given filter set ID
func (c *Client) GetFilterSet(ID string) (*model.FilterSet, error) {
	var response model.FilterSet

	url := fmt.Sprintf("/api/v1/filter-sets/%s/", ID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateFilterSet will create a new filter set
func (c *Client) CreateFilterSet(filterSet model.CreateFilterSet) (*CreateFilterSetResponse, error) {
	var response CreateFilterSetResponse

	url := "/api/v1/filter-sets/"
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(filterSet).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetEligibilityCount returns the number of participants matching a set of
// filters, without creating a study.
func (c *Client) GetEligibilityCount(payload EligibilityCountPayload) (*EligibilityCountResponse, error) {
	var response EligibilityCountResponse

	const url = "/api/v1/eligibility-count/"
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

// GetRewardRecommendations will return Prolific's recommended reward-per-hour
// rates for a workspace and currency, optionally scoped to a set of screener
// filter IDs.
func (c *Client) GetRewardRecommendations(workspaceID, currency string, screenerIDs []string) (*RewardRecommendationsResponse, error) {
	var response RewardRecommendationsResponse

	query := url.Values{}
	query.Set(paramWorkspaceID, workspaceID)
	query.Set("currency", currency)
	if len(screenerIDs) > 0 {
		query.Set("screener_ids", strings.Join(screenerIDs, ","))
	}

	requestURL := "/api/v1/reward-recommendations/?" + query.Encode()
	_, err := c.ExecuteBuilder().GetInto(requestURL, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}
