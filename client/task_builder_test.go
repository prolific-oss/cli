package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFormatBatchErrorBody(t *testing.T) {
	tests := []struct {
		name     string
		body     []byte
		expected string
	}{
		{
			name:     "non-JSON body returned as-is",
			body:     []byte("internal server error"),
			expected: "internal server error",
		},
		{
			name:     "non-INVALID_BATCH_ITEMS error returned as-is",
			body:     []byte(`{"type":"SOME_OTHER_ERROR","message":"something went wrong"}`),
			expected: `{"type":"SOME_OTHER_ERROR","message":"something went wrong"}`,
		},
		{
			name:     "INVALID_BATCH_ITEMS with no issues",
			body:     []byte(`{"type":"INVALID_BATCH_ITEMS","issues":[]}`),
			expected: "batch_items validation failed:",
		},
		{
			name:     "INVALID_BATCH_ITEMS with single issue, no field",
			body:     []byte(`{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"description is required"}]}`),
			expected: "batch_items validation failed:\n  Page 1, Row 1, Column 1, Item 1 (free_text): description is required",
		},
		{
			name:     "INVALID_BATCH_ITEMS with field reference",
			body:     []byte(`{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":1,"column":0,"item":2,"type":"dataset_field","field":"missing_col","message":"Field does not exist in the dataset schema"}]}`),
			expected: "batch_items validation failed:\n  Page 1, Row 2, Column 1, Item 3 (dataset_field) \"missing_col\": Field does not exist in the dataset schema",
		},
		{
			name:     "INVALID_BATCH_ITEMS with multiple issues",
			body:     []byte(`{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"description is required"},{"page":1,"row":2,"column":1,"item":3,"type":"multiple_choice","message":"answer_limit exceeds number of options"}]}`),
			expected: "batch_items validation failed:\n  Page 1, Row 1, Column 1, Item 1 (free_text): description is required\n  Page 2, Row 3, Column 2, Item 4 (multiple_choice): answer_limit exceeds number of options",
		},
		{
			// A non-content-block item (e.g. an instruction) on a display_position "intro"/"outro"
			// page — see DISPLAY_POSITION_CONTENT_ONLY_MESSAGE in data-collection-tool. No `field`
			// is set for this issue type, so it should format the same as any other fieldless issue.
			name:     "INVALID_BATCH_ITEMS with display_position content-only violation",
			body:     []byte(`{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"Pages with display_position \"intro\" or \"outro\" may only contain image or rich_text content blocks"}]}`),
			expected: `batch_items validation failed:` + "\n" + `  Page 1, Row 1, Column 1, Item 1 (free_text): Pages with display_position "intro" or "outro" may only contain image or rich_text content blocks`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatBatchErrorBody(tt.body)
			if got != tt.expected {
				t.Fatalf("expected:\n%q\ngot:\n%q", tt.expected, got)
			}
		})
	}
}

// TestUpdateAITaskBuilderBatch characterizes the current error-branching behaviour
// before any ExecuteBuilder migration: it does typed error inspection
// (errors.As for *UnrecognizedAPIError) directly on the raw error from
// Client.Execute, which only works because that error isn't wrapped before
// the check. Any migration must preserve this or the INVALID_BATCH_ITEMS
// formatting silently stops firing.
func TestUpdateAITaskBuilderBatch(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    string
		wantOK     bool
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			body:       `{"batch_id":"batch-1"}`,
			wantOK:     true,
		},
		{
			name:       "INVALID_BATCH_ITEMS on a 4xx response is formatted via errors.As(*UnrecognizedAPIError)",
			statusCode: http.StatusBadRequest,
			body:       `{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"description is required"}]}`,
			wantErr:    "unable to update batch: batch_items validation failed:\n  Page 1, Row 1, Column 1, Item 1 (free_text): description is required",
		},
		{
			name:       "INVALID_BATCH_ITEMS on a non-error success status is formatted via the StatusCode check",
			statusCode: http.StatusAccepted,
			body:       `{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"description is required"}]}`,
			wantErr:    "unable to update batch: batch_items validation failed:\n  Page 1, Row 1, Column 1, Item 1 (free_text): description is required",
		},
		{
			name:       "a recognized error shape on a 4xx response takes the generic error path, not formatBatchErrorBody",
			statusCode: http.StatusBadRequest,
			body:       `{"detail":"batch not found"}`,
			wantErr:    "unable to fulfil request",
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

			c := Client{
				Client:  server.Client(),
				BaseURL: server.URL,
				Token:   "test-token",
			}

			resp, err := c.UpdateAITaskBuilderBatch(UpdateBatchParams{BatchID: "batch-1", Name: "updated"})

			if tt.wantOK {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				if resp == nil {
					t.Fatalf("expected a response, got nil")
				}
				return
			}

			if err == nil {
				t.Fatalf("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error to contain %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

// TestCreateAITaskBuilderBatch characterizes the same errors.As(*UnrecognizedAPIError)
// pattern as TestUpdateAITaskBuilderBatch above.
func TestCreateAITaskBuilderBatch(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    string
		wantOK     bool
	}{
		{
			name:       "success",
			statusCode: http.StatusCreated,
			body:       `{"batch_id":"batch-1"}`,
			wantOK:     true,
		},
		{
			name:       "INVALID_BATCH_ITEMS on a 4xx response is formatted via errors.As(*UnrecognizedAPIError)",
			statusCode: http.StatusBadRequest,
			body:       `{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"description is required"}]}`,
			wantErr:    "unable to create batch: batch_items validation failed:\n  Page 1, Row 1, Column 1, Item 1 (free_text): description is required",
		},
		{
			name:       "INVALID_BATCH_ITEMS on a non-error success status is formatted via the StatusCode check",
			statusCode: http.StatusOK,
			body:       `{"type":"INVALID_BATCH_ITEMS","issues":[{"page":0,"row":0,"column":0,"item":0,"type":"free_text","message":"description is required"}]}`,
			wantErr:    "unable to create batch: batch_items validation failed:\n  Page 1, Row 1, Column 1, Item 1 (free_text): description is required",
		},
		{
			name:       "a recognized error shape on a 4xx response takes the generic error path, not formatBatchErrorBody",
			statusCode: http.StatusBadRequest,
			body:       `{"detail":"workspace not found"}`,
			wantErr:    "unable to fulfil request",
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

			c := Client{
				Client:  server.Client(),
				BaseURL: server.URL,
				Token:   "test-token",
			}

			resp, err := c.CreateAITaskBuilderBatch(CreateBatchParams{
				Name: "batch", WorkspaceID: "ws-1", DatasetID: "ds-1",
				TaskName: "task", TaskIntroduction: "intro", TaskSteps: "steps",
			})

			if tt.wantOK {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				if resp == nil {
					t.Fatalf("expected a response, got nil")
				}
				return
			}

			if err == nil {
				t.Fatalf("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error to contain %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

// TestUpdateAITaskBuilderBatchSendsTheReviewRequest guards the request body: the rubrics and the notes setting are
// replaced together, so `justification` is sent even when it is false (an omitted one turns the notes box off), and an
// update that does not touch the rubrics sends no `review`.
func TestUpdateAITaskBuilderBatchSendsTheReviewRequest(t *testing.T) {
	send := func(t *testing.T, params UpdateBatchParams) map[string]any {
		t.Helper()
		var got map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatalf("expected a JSON body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"batch-1"}`))
		}))
		defer server.Close()

		c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}
		if _, err := c.UpdateAITaskBuilderBatch(params); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		return got
	}

	t.Run("sends the rubrics and a notes setting of false", func(t *testing.T) {
		body := send(t, UpdateBatchParams{BatchID: "batch-1", Review: &ReviewUpdateParams{
			Rubrics: []ReviewRubric{{Description: "Accurate?", ScoringScheme: "pass_fail_unsure"}},
		}})

		review, _ := body["review"].(map[string]any)
		if justification, ok := review["justification"]; !ok || justification != false {
			t.Fatalf("expected justification false to be sent; got %v", review)
		}
		if rubrics, _ := review["rubrics"].([]any); len(rubrics) != 1 {
			t.Fatalf("expected one rubric; got %v", review["rubrics"])
		}
	})

	t.Run("an update that leaves the rubrics alone sends no review", func(t *testing.T) {
		body := send(t, UpdateBatchParams{BatchID: "batch-1", Name: "New name"})

		if _, ok := body["review"]; ok {
			t.Fatalf("expected no review; got %v", body["review"])
		}
	})
}

// TestUpdateAITaskBuilderBatchShowsTheLockedRubricsMessage checks that a user who tries to change the rubrics after
// reviewers have responded is told why, in the API's own words.
func TestUpdateAITaskBuilderBatchShowsTheLockedRubricsMessage(t *testing.T) {
	const message = "The rubrics of a review batch cannot be changed once reviewers have responded."
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"message":"` + message + `"}`))
	}))
	defer server.Close()

	c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}
	_, err := c.UpdateAITaskBuilderBatch(UpdateBatchParams{BatchID: "batch-1", Review: &ReviewUpdateParams{
		Rubrics: []ReviewRubric{{Description: "Accurate?", ScoringScheme: "pass_fail_unsure"}},
	}})

	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("expected the error to contain %q; got %v", message, err)
	}
}

// TestCreateAITaskBuilderBatchSendsTheReviewRequest guards the request body: a review batch sends `review` and no
// `dataset_id` (the API refuses one with the other), and a batch that is not a review sends no `review`.
func TestCreateAITaskBuilderBatchSendsTheReviewRequest(t *testing.T) {
	send := func(t *testing.T, params CreateBatchParams) map[string]any {
		t.Helper()
		var got map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatalf("expected a JSON body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"batch-1","review":{"round":1,"sample_rate_bps":1000,"review_dataset_id":"rd-1","backfill_requested":true}}`))
		}))
		defer server.Close()

		c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}
		resp, err := c.CreateAITaskBuilderBatch(params)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if resp.Review == nil || resp.Review.ReviewDatasetID != "rd-1" || !resp.Review.BackfillRequested {
			t.Fatalf("expected the review result to be read; got %+v", resp.Review)
		}
		return got
	}
	base := CreateBatchParams{Name: "batch", WorkspaceID: "ws-1", TaskName: "task", TaskIntroduction: "intro", TaskSteps: "steps"}

	t.Run("a review batch sends review and no dataset_id", func(t *testing.T) {
		params := base
		params.Review = &ReviewParams{
			SourceBatchID: "source-1",
			SampleRateBps: 1000,
			Rubrics:       []ReviewRubric{{Description: "Accurate?", ScoringScheme: "pass_fail_unsure"}},
			Justification: true,
		}
		body := send(t, params)

		if _, ok := body["dataset_id"]; ok {
			t.Fatalf("expected no dataset_id; got %v", body["dataset_id"])
		}
		review, _ := body["review"].(map[string]any)
		if review["source_batch_id"] != "source-1" || review["sample_rate_bps"] != float64(1000) || review["justification"] != true {
			t.Fatalf("unexpected review body: %v", review)
		}
		// No study given, so the review covers every study on the batch and none is sent.
		if _, ok := review["study_id"]; ok {
			t.Fatalf("expected no study_id; got %v", review["study_id"])
		}
		rubrics, _ := review["rubrics"].([]any)
		if len(rubrics) != 1 {
			t.Fatalf("expected one rubric; got %v", review["rubrics"])
		}
	})

	t.Run("a review limited to a study sends its id", func(t *testing.T) {
		params := base
		params.Review = &ReviewParams{
			SourceBatchID: "source-1",
			StudyID:       "6ac6ce260218ce7b7b0e05d3",
			SampleRateBps: 1000,
			Rubrics:       []ReviewRubric{{Description: "Accurate?", ScoringScheme: "pass_fail_unsure"}},
		}
		review, _ := send(t, params)["review"].(map[string]any)

		if review["study_id"] != "6ac6ce260218ce7b7b0e05d3" {
			t.Fatalf("expected the study id to be sent; got %v", review["study_id"])
		}
	})

	t.Run("a batch that is not a review sends dataset_id and no review", func(t *testing.T) {
		params := base
		params.DatasetID = "ds-1"
		body := send(t, params)

		if body["dataset_id"] != "ds-1" {
			t.Fatalf("expected dataset_id ds-1; got %v", body["dataset_id"])
		}
		if _, ok := body["review"]; ok {
			t.Fatalf("expected no review; got %v", body["review"])
		}
	})
}

func TestDuplicateCollectionRequest(t *testing.T) {
	tests := []struct {
		name     string
		argName  string
		wantBody string
	}{
		{name: "omits the name so the API names the copy", argName: "", wantBody: `{}`},
		{name: "sends the name", argName: "Round two", wantBody: `{"name":"Round two"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body strings.Builder
				_, _ = io.Copy(&body, r.Body)
				gotMethod, gotPath, gotBody = r.Method, r.URL.Path, strings.TrimSpace(body.String())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"new-id","name":"Product feedback (Copy)"}`))
			}))
			defer server.Close()

			c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}

			got, err := c.DuplicateCollection("coll-1", tt.argName)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if gotMethod != http.MethodPost || gotPath != "/api/v1/data-collection/collections/coll-1/duplicate" {
				t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
			}
			if gotBody != tt.wantBody {
				t.Fatalf("expected body %s, got %s", tt.wantBody, gotBody)
			}
			if got.ID != "new-id" || got.Name != "Product feedback (Copy)" {
				t.Fatalf("unexpected response %+v", got)
			}
		})
	}
}

func TestDuplicateCollectionFailsOnNon201(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Collection not found"}`))
	}))
	defer server.Close()

	c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}

	if _, err := c.DuplicateCollection("missing", ""); err == nil {
		t.Fatal("expected an error")
	}
}

func TestDuplicateAITaskBuilderBatchRequest(t *testing.T) {
	tests := []struct {
		name       string
		argName    string
		newDataset bool
		wantBody   string
	}{
		{name: "sends an empty body by default", wantBody: `{}`},
		{name: "sends the name", argName: "Round two", wantBody: `{"name":"Round two"}`},
		{name: "sends upload_new_dataset", newDataset: true, wantBody: `{"upload_new_dataset":true}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body strings.Builder
				_, _ = io.Copy(&body, r.Body)
				gotMethod, gotPath, gotBody = r.Method, r.URL.Path, strings.TrimSpace(body.String())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"new-id","name":"Batch (Copy)"}`))
			}))
			defer server.Close()

			c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}

			got, err := c.DuplicateAITaskBuilderBatch("batch-1", tt.argName, tt.newDataset)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if gotMethod != http.MethodPost || gotPath != "/api/v1/data-collection/batches/batch-1/duplicate" {
				t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
			}
			if gotBody != tt.wantBody {
				t.Fatalf("expected body %s, got %s", tt.wantBody, gotBody)
			}
			if got.ID != "new-id" {
				t.Fatalf("unexpected response %+v", got)
			}
		})
	}
}

func TestDuplicateAITaskBuilderBatchFailsOnNon201(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Batch not found"}`))
	}))
	defer server.Close()

	c := Client{Client: server.Client(), BaseURL: server.URL, Token: "test-token"}

	if _, err := c.DuplicateAITaskBuilderBatch("missing", "", false); err == nil {
		t.Fatal("expected an error")
	}
}
