package client

import (
	"fmt"
	"io"
	"net/http"

	"github.com/prolific-oss/cli/model"
)

// GetCollections will return a list of Collection objects for a workspace.
func (c *Client) GetCollections(workspaceID string, limit, offset int) (*ListCollectionsResponse, error) {
	var response ListCollectionsResponse

	url := fmt.Sprintf("/api/v1/data-collection/collections?workspace_id=%s&limit=%v&offset=%v", workspaceID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetCollection will return a single Collection by ID.
func (c *Client) GetCollection(ID string) (*model.Collection, error) {
	var response model.Collection

	url := fmt.Sprintf("/api/v1/data-collection/collections/%s", ID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// InitiateCollectionExport starts a collection export job via POST.
// Returns "generating" + ExportID (202) if a new job was enqueued,
// or "complete" + URL immediately (200) if a valid export already exists.
// filter optionally slices the export down to responses for a specific
// study_id and/or a from/to created_at date range; a zero-value ExportFilter
// requests a full, unfiltered export.
func (c *Client) InitiateCollectionExport(collectionID string, filter ExportFilter) (*CollectionExportResponse, error) {
	var response CollectionExportResponse

	url := fmt.Sprintf("/api/v1/data-collection/collections/%s/export%s", collectionID, filter.query())
	_, err := c.ExecuteBuilder().PostRequest(url).Decode(&response).Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetCollectionExportStatus polls the status of an in-progress export job.
// Returns "generating", "complete" (with URL), or "failed".
func (c *Client) GetCollectionExportStatus(collectionID, exportID string) (*CollectionExportResponse, error) {
	var response CollectionExportResponse

	url := fmt.Sprintf("/api/v1/data-collection/collections/%s/export/%s", collectionID, exportID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ListCollectionExportJobs returns every export job requested for a
// collection, most recent first. Manually deleted jobs are excluded.
func (c *Client) ListCollectionExportJobs(collectionID string) ([]ExportJobListItem, error) {
	var response []ExportJobListItem

	url := fmt.Sprintf("/api/v1/data-collection/collections/%s/export", collectionID)
	_, err := c.Execute(http.MethodGet, url, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("unable to fulfil request %s: %s", url, err)
	}

	return response, nil
}

// DeleteCollectionExport permanently deletes an export job and, if it
// completed, its ZIP archive. An export that is still generating cannot be
// deleted (the API returns 409 Conflict).
func (c *Client) DeleteCollectionExport(collectionID, exportID string) error {
	url := fmt.Sprintf("/api/v1/data-collection/collections/%s/export/%s", collectionID, exportID)
	httpResponse, err := c.Execute(http.MethodDelete, url, nil, nil)
	if err != nil {
		return fmt.Errorf("unable to fulfil request %s: %s", url, err)
	}

	if httpResponse.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(httpResponse.Body)
		return fmt.Errorf("unexpected status code %d: %s", httpResponse.StatusCode, string(body))
	}

	return nil
}

// UpdateCollection will update a collection with the given ID
func (c *Client) UpdateCollection(ID string, collection model.UpdateCollection) (*model.Collection, error) {
	var response model.Collection

	url := fmt.Sprintf("/api/v1/data-collection/collections/%s/", ID)
	_, err := c.ExecuteBuilder().
		PutRequest(url).
		Body(collection).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DuplicateCollection will copy a collection into the same workspace. An empty
// name leaves the API to name the copy "<original name> (Copy)".
func (c *Client) DuplicateCollection(ID, name string) (*model.Collection, error) {
	var response model.Collection

	payload := struct {
		Name string `json:"name,omitempty"`
	}{Name: name}

	url := fmt.Sprintf("/api/v1/data-collection/collections/%s/duplicate", ID)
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
