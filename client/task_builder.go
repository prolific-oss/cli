package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/prolific-oss/cli/model"
)

// UpdateAITaskBuilderBatch will update a Task Builder batch.
func (c *Client) UpdateAITaskBuilderBatch(params UpdateBatchParams) (*UpdateAITaskBuilderBatchResponse, error) {
	var response UpdateAITaskBuilderBatchResponse

	payload := UpdateAITaskBuilderBatchPayload{
		Name:        params.Name,
		DatasetID:   params.DatasetID,
		TaskDetails: params.TaskDetails,
		BatchItems:  params.BatchItems,
		AutoSync:    params.AutoSync,
		Review:      params.Review,
	}

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s", params.BatchID)
	httpResponse, err := c.ExecuteBuilder().
		PatchRequest(url).
		Body(payload).
		Decode(&response).
		Execute()
	if err != nil {
		var apiErr *UnrecognizedAPIError
		if errors.As(err, &apiErr) {
			return nil, fmt.Errorf("unable to update batch: %s", formatBatchErrorBody(apiErr.Body))
		}
		return nil, err
	}

	if httpResponse.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResponse.Body)
		return nil, fmt.Errorf("unable to update batch: %s", formatBatchErrorBody(body))
	}

	return &response, nil
}

// GetAITaskBuilderBatch will return details of a Task Builder batch.
func (c *Client) GetAITaskBuilderBatch(batchID string) (*GetAITaskBuilderBatchResponse, error) {
	var response GetAITaskBuilderBatchResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s", batchID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DuplicateAITaskBuilderBatch will copy a Task Builder batch. An empty name
// leaves the API to name the copy "<original name> (Copy)". The copy shares the
// original's dataset unless uploadNewDataset is set, which leaves it without one.
func (c *Client) DuplicateAITaskBuilderBatch(batchID, name string, uploadNewDataset bool) (*CreateAITaskBuilderBatchResponse, error) {
	var response CreateAITaskBuilderBatchResponse

	payload := struct {
		Name             string `json:"name,omitempty"`
		UploadNewDataset bool   `json:"upload_new_dataset,omitempty"`
	}{Name: name, UploadNewDataset: uploadNewDataset}

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/duplicate", batchID)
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

// GetAITaskBuilderBatchStatus will return the status of a Task Builder batch.
func (c *Client) GetAITaskBuilderBatchStatus(batchID string) (*GetAITaskBuilderBatchStatusResponse, error) {
	var response GetAITaskBuilderBatchStatusResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/status", batchID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetAITaskBuilderBatches will return the batches for a given workspace.
func (c *Client) GetAITaskBuilderBatches(workspaceID string) (*GetAITaskBuilderBatchesResponse, error) {
	var response GetAITaskBuilderBatchesResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/?workspace_id=%s", workspaceID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetAITaskBuilderResponses will return the responses for a Task Builder batch.
func (c *Client) GetAITaskBuilderResponses(batchID string) (*GetAITaskBuilderResponsesResponse, error) {
	var response GetAITaskBuilderResponsesResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/responses", batchID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetAITaskBuilderTasks will return the tasks for a Task Builder batch.
func (c *Client) GetAITaskBuilderTasks(batchID string) (*GetAITaskBuilderTasksResponse, error) {
	var response GetAITaskBuilderTasksResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/tasks", batchID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetAITaskBuilderTaskGroups will return the task group IDs for a Task Builder batch.
func (c *Client) GetAITaskBuilderTaskGroups(batchID string) (*GetAITaskBuilderTaskGroupsResponse, error) {
	var response GetAITaskBuilderTaskGroupsResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/task-groups", batchID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// InitiateBatchExport starts a batch export job via POST.
// Returns "generating" + ExportID (202) if a new job was enqueued,
// or "complete" + URL immediately (200) if a valid export already exists.
// filter optionally slices the export down to responses for a specific
// study_id and/or a from/to created_at date range; a zero-value ExportFilter
// requests a full, unfiltered export.
func (c *Client) InitiateBatchExport(batchID string, filter ExportFilter) (*BatchExportResponse, error) {
	var response BatchExportResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/export%s", batchID, filter.query())
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Status(http.StatusOK, http.StatusAccepted).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetBatchExportStatus polls the status of an in-progress batch export job.
// Returns "generating", "complete" (with URL), or "failed".
func (c *Client) GetBatchExportStatus(batchID, exportID string) (*BatchExportResponse, error) {
	var response BatchExportResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/export/%s", batchID, exportID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ListBatchExportJobs returns every export job requested for a batch, most
// recent first. Manually deleted jobs are excluded.
func (c *Client) ListBatchExportJobs(batchID string) ([]ExportJobListItem, error) {
	var response []ExportJobListItem

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/export", batchID)
	httpResponse, err := c.Execute(http.MethodGet, url, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("unable to fulfil request %s: %s", url, err)
	}

	if httpResponse.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResponse.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", httpResponse.StatusCode, string(body))
	}

	return response, nil
}

// DeleteBatchExport permanently deletes an export job and, if it completed,
// its ZIP archive. An export that is still generating cannot be deleted (the
// API returns 409 Conflict).
func (c *Client) DeleteBatchExport(batchID, exportID string) error {
	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/export/%s", batchID, exportID)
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

// SyncAITaskBuilderBatch starts an async sync job that extends a batch with tasks
// created from datapoints appended to its dataset since setup or the last sync.
// Returns the created job (status "queued") including its sync_id.
func (c *Client) SyncAITaskBuilderBatch(batchID string) (*AITaskBuilderBatchSyncResponse, error) {
	var response AITaskBuilderBatchSyncResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/sync", batchID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Status(http.StatusOK, http.StatusAccepted).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetAITaskBuilderBatchSyncStatus polls the status of an in-progress batch sync
// job. Returns "queued", "processing", "complete" (with outcome counts), or
// "failed" (with a reason).
func (c *Client) GetAITaskBuilderBatchSyncStatus(batchID, syncID string) (*AITaskBuilderBatchSyncResponse, error) {
	var response AITaskBuilderBatchSyncResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/syncs/%s", batchID, syncID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetAITaskBuilderDataset will return a Task Builder dataset by ID.
func (c *Client) GetAITaskBuilderDataset(datasetID string) (*GetAITaskBuilderDatasetResponse, error) {
	var response GetAITaskBuilderDatasetResponse

	url := fmt.Sprintf("/api/v1/data-collection/datasets/%s", datasetID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetAITaskBuilderDatasetStatus will return the status of a Task Builder dataset.
func (c *Client) GetAITaskBuilderDatasetStatus(datasetID string) (*GetAITaskBuilderDatasetStatusResponse, error) {
	var response GetAITaskBuilderDatasetStatusResponse

	url := fmt.Sprintf("/api/v1/data-collection/datasets/%s/status", datasetID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetAITaskBuilderDatasetUploadURL will get an upload URL for a Task Builder dataset.
func (c *Client) GetAITaskBuilderDatasetUploadURL(datasetID, fileName string) (*GetAITaskBuilderDatasetUploadURLResponse, error) {
	var response GetAITaskBuilderDatasetUploadURLResponse

	url := fmt.Sprintf("/api/v1/data-collection/datasets/%s/upload-url/%s", datasetID, fileName)
	_, err := c.ExecuteBuilder().
		GetRequest(url).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetAITaskBuilderDatasetImportStatus returns the status of a dataset import job.
func (c *Client) GetAITaskBuilderDatasetImportStatus(datasetID, importID string) (*GetAITaskBuilderDatasetImportStatusResponse, error) {
	var response GetAITaskBuilderDatasetImportStatusResponse

	url := fmt.Sprintf("/api/v1/data-collection/datasets/%s/imports/%s", datasetID, importID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateAITaskBuilderBatch will create a Task Builder batch.
func (c *Client) CreateAITaskBuilderBatch(params CreateBatchParams) (*CreateAITaskBuilderBatchResponse, error) {
	var response CreateAITaskBuilderBatchResponse

	payload := CreateAITaskBuilderBatchPayload{
		Name:        params.Name,
		WorkspaceID: params.WorkspaceID,
		DatasetID:   params.DatasetID,
		TaskDetails: TaskDetails{
			TaskName:         params.TaskName,
			TaskIntroduction: params.TaskIntroduction,
			TaskSteps:        params.TaskSteps,
		},
		BatchItems: params.BatchItems,
		AutoSync:   params.AutoSync,
		Review:     params.Review,
	}

	url := "/api/v1/data-collection/batches"
	httpResponse, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Decode(&response).
		Execute()
	if err != nil {
		var apiErr *UnrecognizedAPIError
		if errors.As(err, &apiErr) {
			return nil, fmt.Errorf("unable to create batch: %s", formatBatchErrorBody(apiErr.Body))
		}
		return nil, err
	}

	if httpResponse.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(httpResponse.Body)
		return nil, fmt.Errorf("unable to create batch: %s", formatBatchErrorBody(body))
	}

	return &response, nil
}

// CreateAITaskBuilderInstructions will create instructions for a Task Builder batch.
func (c *Client) CreateAITaskBuilderInstructions(batchID string, instructions CreateAITaskBuilderInstructionsPayload) (*CreateAITaskBuilderInstructionsResponse, error) {
	var response CreateAITaskBuilderInstructionsResponse

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/instructions", batchID)
	httpResponse, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(instructions).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	if httpResponse.Header.Get("Deprecation") != "" {
		sunset := httpResponse.Header.Get("Sunset")
		fmt.Fprintln(os.Stderr, "Warning: This instructions endpoint is deprecated.")
		if sunset != "" {
			fmt.Fprintf(os.Stderr, "It will be sunset on: %s\n", sunset)
		}
		fmt.Fprintln(os.Stderr, "Manage instructions via batch_items instead.")
	}

	return &response, nil
}

// SetupAITaskBuilderBatch will setup a Task Builder batch.
func (c *Client) SetupAITaskBuilderBatch(batchID, datasetID string, tasksPerGroup int) (*SetupAITaskBuilderBatchResponse, error) {
	var response SetupAITaskBuilderBatchResponse

	payload := SetupAITaskBuilderBatchPayload{
		DatasetID:     datasetID,
		TasksPerGroup: tasksPerGroup,
	}

	url := fmt.Sprintf("/api/v1/data-collection/batches/%s/setup", batchID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Status(http.StatusAccepted).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateAITaskBuilderDataset will create a new Task Builder dataset.
// The workspaceID parameter specifies which workspace the dataset belongs to.
func (c *Client) CreateAITaskBuilderDataset(workspaceID string, payload CreateAITaskBuilderDatasetPayload) (*CreateAITaskBuilderDatasetResponse, error) {
	var response CreateAITaskBuilderDatasetResponse

	// Ensure workspace_id in payload matches the parameter
	payload.WorkspaceID = workspaceID

	url := "/api/v1/data-collection/datasets"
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

// CreateAITaskBuilderCollection creates a new Task Builder collection.
func (c *Client) CreateAITaskBuilderCollection(payload model.CreateAITaskBuilderCollection) (*CreateAITaskBuilderCollectionResponse, error) {
	var response CreateAITaskBuilderCollectionResponse

	url := "/api/v1/data-collection/collections"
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

// formatBatchErrorBody returns a human-readable error string from a batch API error response body.
// For INVALID_BATCH_ITEMS errors it formats each validation issue; otherwise it returns the raw body.
func formatBatchErrorBody(body []byte) string {
	var apiErr struct {
		Type   string `json:"type"`
		Issues []struct {
			Page    int    `json:"page"`
			Row     int    `json:"row"`
			Column  int    `json:"column"`
			Item    int    `json:"item"`
			Type    string `json:"type"`
			Field   string `json:"field,omitempty"`
			Message string `json:"message"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(body, &apiErr); err != nil || apiErr.Type != "INVALID_BATCH_ITEMS" {
		return string(body)
	}

	msg := "batch_items validation failed:"
	for _, issue := range apiErr.Issues {
		location := fmt.Sprintf("Page %d, Row %d, Column %d, Item %d (%s)",
			issue.Page+1, issue.Row+1, issue.Column+1, issue.Item+1, issue.Type)
		if issue.Field != "" {
			location = fmt.Sprintf("%s %q", location, issue.Field)
		}
		msg += fmt.Sprintf("\n  %s: %s", location, issue.Message)
	}
	return msg
}
