// Package contracttest verifies that the client package matches the Prolific OpenAPI spec.
//
// Two tests:
//   - TestAPICoverage: every operationId in openapi.yaml must appear in the operations table
//     (as a concrete client call or with an explicit skip reason).
//   - TestClientMatchesAPISpec: uses kin-openapi to validate the HTTP request that each client
//     method sends against the spec schema (method, path, query params, body fields/types).
//
// Skip tags used in the operations table:
//   - OUTOFSCOPE   — no CLI command exists or is planned for this endpoint
//   - SPECMISMATCH — client request diverges from the spec; needs a fix
//   - HARNESSGAP   — client behaviour is correct; kin-openapi can't validate this shape
//   - NOTINSPEC    — endpoint is implemented and reachable but not yet in the published spec.
//     This does not mean it is generally released: it may be dark-launched, behind a flag,
//     or awaiting docs, so it is not guaranteed to work for every account.
//     The entry keeps its call so validation starts the moment the spec publishes:
//     TestAPICoverage fails once the operationId appears, prompting removal of the skip.
//   - UNADVERTISED — endpoint is in the published spec, but is deliberately kept out of the
//     README coverage table while it is rolled out gradually. Like NOTINSPEC, the entry keeps its
//     call, and the call is validated against the spec. Remove the skip once the rollout is
//     announced, and the endpoint is listed like any other.

package contracttest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/prolific-oss/cli/client"
	"github.com/prolific-oss/cli/model"
	"gopkg.in/yaml.v3"
)

const (
	specURL  = "https://docs.prolific.com/openapi.yaml"
	specFile = "openapi.yaml"
)

func TestMain(m *testing.M) {
	if err := downloadSpec(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to download spec: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func downloadSpec() error {
	_ = os.Remove(specFile) // best-effort cleanup before re-downloading
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, specURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", specURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %s", specURL, resp.Status)
	}
	f, err := os.Create(specFile)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

// findRoute locates the matching OpenAPI route for r, tolerating trailing-slash
// differences between the client and the spec (the API accepts both forms).
func findRoute(router routers.Router, r *http.Request) (*routers.Route, map[string]string, error) {
	route, params, err := router.FindRoute(r)
	if err == nil {
		return route, params, nil
	}
	// Retry with trailing slash toggled.
	r2 := r.Clone(context.Background())
	if strings.HasSuffix(r.URL.Path, "/") {
		r2.URL.Path = strings.TrimRight(r.URL.Path, "/")
		if r2.URL.Path == "" {
			r2.URL.Path = "/"
		}
	} else {
		r2.URL.Path = r.URL.Path + "/"
	}
	return router.FindRoute(r2)
}

type operation struct {
	operationID string
	call        func(*client.Client) // nil when skipped, except NOTINSPEC and UNADVERTISED entries which keep their call
	skip        string               // required reason when call is nil; prefix with a tag from the package doc
}

// isUnadvertised reports whether the operation is in the spec but deliberately held back
// from the README coverage table. Unlike other skips, its call is still validated.
func isUnadvertised(op operation) bool {
	return strings.HasPrefix(op.skip, "UNADVERTISED")
}

// operations maps every operationId in openapi.yaml to either a client method call
// or an explicit skip reason. Any operationId missing from this table will cause
// TestAPICoverage to fail.
var operations = []operation{
	// Workspaces
	{operationID: "workspaces_GetWorkspaces", call: func(c *client.Client) { c.GetWorkspaces(10, 0) }},
	{operationID: "workspaces_CreateWorkspace", call: func(c *client.Client) { c.CreateWorkspace(model.Workspace{Title: "t", Description: "d"}) }},
	{operationID: "workspaces_GetWorkspace", skip: "OUTOFSCOPE: no CLI command for retrieving a single workspace by ID"},
	{operationID: "workspaces_UpdateWorkspace", skip: "OUTOFSCOPE: no CLI command for updating a workspace"},
	{operationID: "workspaces_GetWorkspaceBalance", call: func(c *client.Client) { c.GetWorkspaceBalance("ws-id") }},

	// Projects
	{operationID: "projects_GetProjects", call: func(c *client.Client) { c.GetProjects("ws-id", 10, 0) }},
	{operationID: "projects_CreateProject", call: func(c *client.Client) { c.CreateProject("ws-id", model.Project{Title: "t"}) }},
	{operationID: "projects_GetProject", call: func(c *client.Client) { c.GetProject("proj-id") }},
	{operationID: "projects_UpdateProject", skip: "OUTOFSCOPE: no CLI command for updating a project"},
	{operationID: "studies_DeleteProjectStudy", skip: "OUTOFSCOPE: no CLI command for removing a study from a project"},

	// Filters
	{operationID: "filters_GetRuleTree", skip: "NOTINSPEC: rule-tree is implemented in the backend but not published in the spec; confirm operationId on publication", call: func(c *client.Client) {
		c.GetFilterRuleTree("ws-id")
	}},
	{operationID: "filters_GetFilters", call: func(c *client.Client) { c.GetFilters("ws-id") }},
	{operationID: "filters_GetFilterBreakdown", skip: "OUTOFSCOPE: no CLI command for the filter breakdown"},
	{operationID: "filters_SearchFilters", skip: "UNADVERTISED: gradual rollout, in the spec but not advertised yet", call: func(c *client.Client) {
		c.SearchFilters("developer", "ws-id", 25, 0)
	}},
	{operationID: "filters_GetFilterChoices", skip: "UNADVERTISED: gradual rollout, in the spec but not advertised yet", call: func(c *client.Client) {
		c.GetFilterChoices("job-title", "ws-id", client.FilterChoicesPageSize, client.DefaultRecordOffset)
	}},
	{operationID: "filters_SearchFilterChoices", skip: "UNADVERTISED: gradual rollout, in the spec but not advertised yet", call: func(c *client.Client) {
		c.SearchFilterChoices("job-title", "nurse", "ws-id", client.FilterChoicesPageSize, client.DefaultRecordOffset)
	}},
	{operationID: "filters_GetEligibleCount", call: func(c *client.Client) {
		c.GetEligibilityCount(client.EligibilityCountPayload{Filters: []model.Filter{}, WorkspaceID: "ws-id"})
	}},

	// Filter Sets
	{operationID: "filterSets_GetFilterSets", call: func(c *client.Client) { c.GetFilterSets("ws-id", 10, 0) }},
	{operationID: "filterSets_CreateFilterSet", call: func(c *client.Client) { c.CreateFilterSet(model.CreateFilterSet{}) }},
	{operationID: "filterSets_GetFilterSet", call: func(c *client.Client) { c.GetFilterSet("fs-id") }},
	{operationID: "filterSets_DeleteFilterSet", skip: "OUTOFSCOPE: no CLI command for deleting a filter set"},
	{operationID: "filterSets_UpdateFilterSet", skip: "OUTOFSCOPE: no CLI command for updating a filter set"},
	{operationID: "filterSets_CloneFilterSet", skip: "OUTOFSCOPE: no CLI command for cloning a filter set"},
	{operationID: "filterSets_LockFilterSet", skip: "OUTOFSCOPE: no CLI command for locking a filter set"},
	{operationID: "filterSets_UnlockFilterSet", skip: "OUTOFSCOPE: no CLI command for unlocking a filter set"},

	// Webhooks
	{operationID: "webhooks_GetEventTypes", call: func(c *client.Client) { c.GetHookEventTypes() }},
	{operationID: "webhooks_GetSecrets", call: func(c *client.Client) { c.GetHookSecrets("ws-id") }},
	{operationID: "webhooks_CreateSecret", call: func(c *client.Client) {
		c.CreateHookSecret(client.CreateSecretPayload{WorkspaceID: "ws-id"})
	}},
	{operationID: "webhooks_GetSubscriptions", call: func(c *client.Client) { c.GetHooks("ws-id", true, 10, 0) }},
	{operationID: "webhooks_CreateSubscription", call: func(c *client.Client) {
		c.CreateHookSubscription(client.CreateHookPayload{
			EventType:   "submission.completed",
			TargetURL:   "https://example.com/hook",
			WorkspaceID: "ws-id",
		})
	}},
	{operationID: "webhooks_GetSubscription", skip: "OUTOFSCOPE: no CLI command for retrieving a single webhook subscription"},
	{operationID: "webhooks_ConfirmSubscription", call: func(c *client.Client) {
		c.ConfirmHookSubscription("sub-id", "secret-value")
	}},
	{operationID: "webhooks_DeleteSubscription", call: func(c *client.Client) { c.DeleteHookSubscription("sub-id") }},
	{operationID: "webhooks_UpdateSubscription", call: func(c *client.Client) {
		c.UpdateHookSubscription("sub-id", client.UpdateHookPayload{})
	}},
	{operationID: "webhooks_GetEvents", call: func(c *client.Client) { c.GetEvents("sub-id", 10, 0) }},

	// Surveys
	{operationID: "surveys_GetSurveys", call: func(c *client.Client) { c.GetSurveys("researcher-id", 10, 0) }},
	{operationID: "surveys_CreateSurvey", call: func(c *client.Client) {
		c.CreateSurvey(model.CreateSurvey{Title: "t", ResearcherID: "researcher-id"})
	}},
	{operationID: "surveys_GetSurvey", call: func(c *client.Client) { c.GetSurvey("survey-id") }},
	{operationID: "surveys_DeleteSurvey", call: func(c *client.Client) { c.DeleteSurvey("survey-id") }},
	{operationID: "surveys_GetResponses", call: func(c *client.Client) { c.GetSurveyResponses("survey-id", 10, 0) }},
	{operationID: "surveys_CreateResponse", call: func(c *client.Client) {
		c.CreateSurveyResponse("survey-id", model.CreateSurveyResponseRequest{
			ParticipantID: "participant-id",
			SubmissionID:  "submission-id",
		})
	}},
	{operationID: "surveys_DeleteResponses", call: func(c *client.Client) { c.DeleteAllSurveyResponses("survey-id") }},
	{operationID: "surveys_GetSummary", call: func(c *client.Client) { c.GetSurveyResponseSummary("survey-id") }},
	{operationID: "surveys_GetResponse", call: func(c *client.Client) { c.GetSurveyResponse("survey-id", "response-id") }},
	{operationID: "surveys_DeleteResponse", call: func(c *client.Client) { c.DeleteSurveyResponse("survey-id", "response-id") }},

	// Task Builder — Batches
	{operationID: "taskBuilder_GetTaskBuilderBatches", call: func(c *client.Client) { c.GetAITaskBuilderBatches("ws-id") }},
	{operationID: "taskBuilder_CreateTaskBuilderBatch", call: func(c *client.Client) {
		c.CreateAITaskBuilderBatch(client.CreateBatchParams{
			Name:        "t",
			WorkspaceID: "ws-id",
			DatasetID:   "ds-id",
		})
	}},
	{operationID: "taskBuilder_GetTaskBuilderBatch", call: func(c *client.Client) { c.GetAITaskBuilderBatch("batch-id") }},
	{operationID: "taskBuilder_UpdateTaskBuilderBatch", call: func(c *client.Client) {
		c.UpdateAITaskBuilderBatch(client.UpdateBatchParams{BatchID: "batch-id", Name: "t"})
	}},
	{operationID: "taskBuilder_GetTaskBuilderBatchStatus", call: func(c *client.Client) { c.GetAITaskBuilderBatchStatus("batch-id") }},
	{operationID: "taskBuilder_SetupTaskBuilderBatch", call: func(c *client.Client) {
		c.SetupAITaskBuilderBatch("batch-id", "ds-id", 5)
	}},
	{operationID: "taskBuilder_GetTaskBuilderBatchTaskResponses", call: func(c *client.Client) { c.GetAITaskBuilderResponses("batch-id") }},
	{operationID: "taskBuilder_GetTaskBuilderBatchReport", skip: "OUTOFSCOPE: no CLI command for batch report; GetAITaskBuilderTasks calls /tasks which is not in the spec"},
	{operationID: "taskBuilder_DuplicateTaskBuilderBatch", call: func(c *client.Client) {
		c.DuplicateAITaskBuilderBatch("batch-id", "t", true)
	}},
	{operationID: "taskBuilder_SyncTaskBuilderBatch", call: func(c *client.Client) { c.SyncAITaskBuilderBatch("batch-id") }},
	{operationID: "taskBuilder_GetBatchSyncStatus", call: func(c *client.Client) { c.GetAITaskBuilderBatchSyncStatus("batch-id", "sync-id") }},
	{operationID: "taskBuilder_RequestBatchExport", call: func(c *client.Client) {
		c.InitiateBatchExport("batch-id", client.ExportFilter{
			StudyID: "study-id",
			From:    "2024-01-01T00:00:00Z",
			To:      "2024-02-01T00:00:00Z",
		})
	}},
	{operationID: "taskBuilder_GetBatchExportStatus", call: func(c *client.Client) { c.GetBatchExportStatus("batch-id", "export-id") }},
	{operationID: "taskBuilder_ListBatchExportJobs", call: func(c *client.Client) { c.ListBatchExportJobs("batch-id") }},
	{operationID: "taskBuilder_DeleteBatchExport", call: func(c *client.Client) { c.DeleteBatchExport("batch-id", "export-id") }},

	// Task Builder — Datasets
	{operationID: "taskBuilder_CreateTaskBuilderDataset", call: func(c *client.Client) {
		c.CreateAITaskBuilderDataset("ws-id", client.CreateAITaskBuilderDatasetPayload{Name: "t"})
	}},
	{operationID: "taskBuilder_UpdateTaskBuilderDataset", skip: "OUTOFSCOPE: no CLI command for updating a dataset"},
	{operationID: "taskBuilder_AppendDatasetDatapoints", skip: "OUTOFSCOPE: no CLI command for appending datapoints to a dataset"},
	{operationID: "taskBuilder_getDatasetUploadUrl", call: func(c *client.Client) { c.GetAITaskBuilderDatasetUploadURL("ds-id", "data.jsonl") }},
	{operationID: "taskBuilder_GetTaskBuilderDataset", call: func(c *client.Client) { c.GetAITaskBuilderDataset("ds-id") }},
	{operationID: "taskBuilder_GetTaskBuilderDatasetStatus", call: func(c *client.Client) { c.GetAITaskBuilderDatasetStatus("ds-id") }},
	{operationID: "taskBuilder_GetDatasetImportStatus", call: func(c *client.Client) {
		c.GetAITaskBuilderDatasetImportStatus("ds-id", "import-id")
	}},
	{operationID: "taskBuilder_GetSchemaMigrationStatus", skip: "OUTOFSCOPE: no CLI command for dataset schema migration status"},

	// Task Builder — Files
	{operationID: "taskBuilder_getFileUploadUrl", skip: "NOTINSPEC: file hosting is behind a workspace gate and not published in the spec; confirm operationId on publication", call: func(c *client.Client) {
		c.GetFileUploadURL("ws-id", "clip.mp4")
	}},
	{operationID: "taskBuilder_DeleteFile", skip: "NOTINSPEC: file hosting is behind a workspace gate and not published in the spec; confirm operationId on publication", call: func(c *client.Client) {
		c.DeleteFile("ws-id", "0123456789abcdef0123456789abcdef", "clip.mp4")
	}},

	// Task Builder — Instructions
	{operationID: "taskBuilder_GetTaskBuilderInstructions", skip: "OUTOFSCOPE: no CLI command for getting task builder instructions"},
	{operationID: "taskBuilder_CreateTaskBuilderInstructions", call: func(c *client.Client) {
		c.CreateAITaskBuilderInstructions("batch-id", client.CreateAITaskBuilderInstructionsPayload{
			Instructions: []client.Instruction{},
		})
	}},
	{operationID: "taskBuilder_UpdateTaskBuilderInstructions", skip: "OUTOFSCOPE: no CLI command for updating task builder instructions"},

	// Task Builder — Collections
	{operationID: "taskBuilder_ListCollections", call: func(c *client.Client) { c.GetCollections("ws-id", 10, 0) }},
	{operationID: "taskBuilder_CreateCollection", call: func(c *client.Client) {
		c.CreateAITaskBuilderCollection(model.CreateAITaskBuilderCollection{
			WorkspaceID:     "ws-id",
			Name:            "t",
			CollectionItems: []model.CollectionPage{},
			TaskDetails:     &model.TaskDetails{TaskName: "t", TaskIntroduction: "t", TaskSteps: "t"},
		})
	}},
	{operationID: "taskBuilder_GetCollection", call: func(c *client.Client) { c.GetCollection("coll-id") }},
	{operationID: "taskBuilder_UpdateCollection", call: func(c *client.Client) {
		c.UpdateCollection("coll-id", model.UpdateCollection{
			Name:            "t",
			CollectionItems: []model.Page{},
			TaskDetails:     &model.TaskDetails{TaskName: "t", TaskIntroduction: "t", TaskSteps: "t"},
		})
	}},
	{operationID: "taskBuilder_DuplicateCollection", call: func(c *client.Client) {
		c.DuplicateCollection("coll-id", "t")
	}},
	{operationID: "taskBuilder_GetCollectionResponses", skip: "OUTOFSCOPE: no CLI command for getting collection responses"},
	{operationID: "taskBuilder_RequestCollectionExport", call: func(c *client.Client) {
		c.InitiateCollectionExport("coll-id", client.ExportFilter{
			StudyID: "study-id",
			From:    "2024-01-01T00:00:00Z",
			To:      "2024-02-01T00:00:00Z",
		})
	}},
	{operationID: "taskBuilder_GetCollectionExportStatus", call: func(c *client.Client) {
		c.GetCollectionExportStatus("coll-id", "export-id")
	}},
	{operationID: "taskBuilder_ListCollectionExportJobs", call: func(c *client.Client) { c.ListCollectionExportJobs("coll-id") }},
	{operationID: "taskBuilder_DeleteCollectionExport", call: func(c *client.Client) { c.DeleteCollectionExport("coll-id", "export-id") }},

	// Invitations
	{operationID: "invitations_CreateInvitation", call: func(c *client.Client) {
		c.CreateInvitation(model.CreateInvitation{
			Association: "ws-id",
			Emails:      []string{"user@example.com"},
			Role:        "WORKSPACE_COLLABORATOR",
		})
	}},

	// Messages
	{operationID: "messages_GetMessages", call: func(c *client.Client) {
		uid := "user-id"
		c.GetMessages(&uid, nil)
	}},
	{operationID: "messages_SendMessage", call: func(c *client.Client) { c.SendMessage("hello", "recipient-id", "study-id") }},
	{operationID: "messages_BulkMessageParticipants", call: func(c *client.Client) {
		c.BulkSendMessage([]string{"p1", "p2"}, "hello", "study-id")
	}},
	{operationID: "messages_SendMessageToParticipantGroup", call: func(c *client.Client) {
		c.SendGroupMessage("group-id", "hello", nil)
	}},
	{operationID: "messages_GetUnreadMessages", call: func(c *client.Client) { c.GetUnreadMessages() }},
	{operationID: "messages_GetConversations", skip: "OUTOFSCOPE: no CLI command for listing conversations"},
	{operationID: "messages_CreateConversation", skip: "OUTOFSCOPE: no CLI command for starting a conversation"},
	{operationID: "messages_GetConversationMessages", skip: "OUTOFSCOPE: no CLI command for retrieving conversation messages"},
	{operationID: "messages_CreateBroadcast", skip: "OUTOFSCOPE: no CLI command for sending broadcasts"},
	{operationID: "messages_GetBroadcasts", skip: "OUTOFSCOPE: no CLI command for listing broadcasts"},
	{operationID: "messages_GetBroadcast", skip: "OUTOFSCOPE: no CLI command for retrieving a broadcast"},

	// Studies
	{operationID: "studies_GetStudies", call: func(c *client.Client) { c.GetStudies("", "") }}, // SearchStudies: client/search_test.go. GetStudiesRaw shares this request: client/study_test.go.
	{operationID: "studies_CreateStudy", call: func(c *client.Client) {
		c.CreateStudy(model.CreateStudy{
			Name:                    "t",
			ExternalStudyURL:        "https://example.com/study?p={{%PROLIFIC_PID%}}",
			ProlificIDOption:        "url_parameters",
			TotalAvailablePlaces:    10,
			EstimatedCompletionTime: 5,
			Reward:                  150,
			DeviceCompatibility:     []string{"desktop"},
		})
	}},
	{operationID: "studies_GetProjectStudies", call: func(c *client.Client) { c.GetStudies("", "proj-id") }}, // GetStudiesRaw shares this request: client/study_test.go.
	{operationID: "studies_DeleteProjectStudy", skip: "OUTOFSCOPE: no CLI command for deleting a study"},
	{operationID: "studies_GetStudy", call: func(c *client.Client) { c.GetStudy("study-id") }},
	{operationID: "studies_DeleteStudy", skip: "OUTOFSCOPE: no CLI command for deleting a study"},
	{operationID: "studies_UpdateStudy", call: func(c *client.Client) {
		c.UpdateStudy("study-id", map[string]any{"name": "updated"})
	}},
	{operationID: "studies_PublishStudy", call: func(c *client.Client) { c.TransitionStudy("study-id", "PUBLISH") }},
	{operationID: "studies_CreateTestStudy", call: func(c *client.Client) { c.TestStudy("study-id") }},
	{operationID: "studies_GetStudyAccessDetailsProgress", skip: "OUTOFSCOPE: no CLI command for access details progress"},
	{operationID: "studies_GetStudyCost", skip: "OUTOFSCOPE: no CLI command for getting study cost"},
	{operationID: "studies_GetStudySubmissions", call: func(c *client.Client) { c.GetSubmissions("study-id", 10, 0) }},
	{operationID: "studies_ListStudyFeedbackResponses", call: func(c *client.Client) { c.GetStudyFeedback("study-id", true, 10, 0) }},
	{operationID: "studies_CountStudySubmissionsByStatus", call: func(c *client.Client) { c.GetStudySubmissionCounts("study-id") }},
	{operationID: "studies_DownloadStudyCredentialReport", call: func(c *client.Client) {
		c.GetStudyCredentialsUsageReportCSV("study-id")
	}},
	{operationID: "studies_ExportStudy", skip: "OUTOFSCOPE: no CLI command for exporting a study as a whole"},
	{operationID: "studies_ExportDemographicData", call: func(c *client.Client) { c.ExportDemographics("study-id") }},
	{operationID: "studies_GetDemographicExportHistory", skip: "OUTOFSCOPE: no CLI command for demographic export history"},
	{operationID: "studies_DuplicateStudy", call: func(c *client.Client) { c.DuplicateStudy("study-id") }},
	{operationID: "studies_CalculateStudyCost", skip: "OUTOFSCOPE: no CLI command for calculating study cost"},
	{operationID: "studies_ListStudyFeedbackResponses", call: func(c *client.Client) { c.GetStudyFeedback("study-id", false, 0, 0) }},

	// Credentials
	{operationID: "credentials_ListCredentialPools", call: func(c *client.Client) { c.ListCredentialPools("ws-id") }},
	{operationID: "credentials_CreateCredentialPool", call: func(c *client.Client) {
		c.CreateCredentialPool("user,pass\nuser2,pass2", "ws-id")
	}},
	{operationID: "credentials_UpdateCredentialPool", call: func(c *client.Client) {
		c.UpdateCredentialPool("pool-id", "user,pass\nuser2,pass2")
	}},

	// Reward Recommendations
	{operationID: "rewardRecommendations_CalculateRewardRecommendations", call: func(c *client.Client) {
		c.GetRewardRecommendations("ws-id", "GBP", []string{"mandarin", "spanish"})
	}},

	// Well-known endpoints
	{operationID: "wellKnownEndpoints_getStudyJwks", skip: "OUTOFSCOPE: JWKS endpoint not needed in CLI"},

	// Submissions
	{operationID: "submissions_GetSubmissions", skip: "OUTOFSCOPE: global submissions list not exposed in CLI; use study-scoped get-study-submissions"},
	{operationID: "submissions_GetSubmission", skip: "OUTOFSCOPE: single submission retrieval not exposed in CLI"},
	{operationID: "submissions_TransitionSubmission", call: func(c *client.Client) {
		c.TransitionSubmission("sub-id", client.TransitionSubmissionPayload{Action: "APPROVE"})
	}},
	{operationID: "submissions_RequestSubmissionReturn", call: func(c *client.Client) {
		c.RequestSubmissionReturn("sub-id", []string{"no longer needed"})
	}},
	{operationID: "submissionFeedbackUpload_GetSubmissionFeedbackUploadUrl", skip: "OUTOFSCOPE: no CLI command for submission feedback upload URL"},
	{operationID: "submissions_BulkApproveSubmissions", call: func(c *client.Client) {
		c.BulkApproveSubmissions(client.BulkApproveSubmissionsPayload{
			SubmissionIDs: []string{"sub-id"},
		})
	}},

	// Bonuses
	{operationID: "bonuses_CreateBonusPayments", call: func(c *client.Client) {
		c.CreateBonusPayments(client.CreateBonusPaymentsPayload{
			StudyID:    "study-id",
			CSVBonuses: "participant-id,1.50",
		})
	}},
	{operationID: "bonuses_PayBonusPayments", call: func(c *client.Client) { c.PayBonusPayments("bonus-id") }},

	// Users
	{operationID: "users_GetUser", call: func(c *client.Client) { c.GetMe() }},
	{operationID: "users_CreateTestParticipantForResearcher", call: func(c *client.Client) {
		c.CreateTestParticipant("test@example.com")
	}},

	// Participant Groups
	{operationID: "participantGroups_GetParticipantGroups", skip: "HARNESSGAP: kin-openapi v0.146.0 mis-decodes a top-level oneOf-of-objects query param under the default form/explode=true style — it always resolves to the last oneOf branch (project_id), discarding an earlier correct match (workspace_id), so oneOf validation fails regardless of how the client sends it. Client's flat workspace_id=X is correct per spec defaults and per the real API (see commit 8c7aae6 / DCP-2272). SearchParticipantGroups parameters are covered in client/search_test.go."},
	{operationID: "participantGroups_CreateParticipantGroup", call: func(c *client.Client) {
		c.CreateParticipantGroup(model.CreateParticipantGroup{Name: "t", WorkspaceID: "ws-id"})
	}},
	{operationID: "participantGroups_GetParticipantGroup", skip: "OUTOFSCOPE: no CLI command for retrieving a single participant group by ID"},
	{operationID: "participantGroups_DeleteParticipantGroup", skip: "OUTOFSCOPE: no CLI command for deleting a participant group"},
	{operationID: "participantGroups_UpdateParticipantGroup", skip: "OUTOFSCOPE: no CLI command for updating a participant group"},
	{operationID: "participantGroups_GetParticipantGroupParticipants", call: func(c *client.Client) { c.GetParticipantGroup("group-id") }},
	{operationID: "participantGroups_AddToParticipantGroup", call: func(c *client.Client) {
		c.AddParticipantGroupMembers("group-id", []string{"p1"})
	}},
	{operationID: "participantGroups_RemoveFromParticipantGroup", call: func(c *client.Client) {
		c.RemoveParticipantGroupMembers("group-id", []string{"p1"})
	}},
}

// canonicalOperationID maps the legacy aiTaskBuilder_ operationId prefix to taskBuilder_. The published spec
// switched prefix when AI Task Builder was renamed to Task Builder, and this lets the coverage table match the spec
// either side of that publish. Remove it once the published spec only uses taskBuilder_.
func canonicalOperationID(id string) string {
	if rest, ok := strings.CutPrefix(id, "aiTaskBuilder_"); ok {
		return "taskBuilder_" + rest
	}
	return id
}

// TestAPICoverage verifies that every operationId in openapi.yaml is accounted for
// in the operations table — either as a concrete client call or with an explicit
// skip reason. Fails when a new endpoint is added to the spec without updating this table.
func TestAPICoverage(t *testing.T) {
	data, err := os.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatalf("failed to read openapi.yaml: %v", err)
	}

	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string `yaml:"operationId"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatalf("failed to parse openapi.yaml: %v", err)
	}

	specOps := map[string]bool{}
	for _, methods := range spec.Paths {
		for _, op := range methods {
			if op.OperationID != "" {
				specOps[canonicalOperationID(op.OperationID)] = true
			}
		}
	}

	covered := map[string]bool{}
	for _, op := range operations {
		covered[op.operationID] = true
		if op.call == nil && op.skip == "" {
			t.Errorf("operation %q has neither a call nor a skip reason", op.operationID)
		}
	}

	for id := range specOps {
		if !covered[id] {
			t.Errorf("operationId %q is in openapi.yaml but not in the coverage table — add a call or skip reason", id)
		}
	}

	for _, op := range operations {
		notInSpec := strings.HasPrefix(op.skip, "NOTINSPEC")
		switch {
		case notInSpec && specOps[op.operationID]:
			t.Errorf("operationId %q is now in openapi.yaml — remove its NOTINSPEC skip so the call is validated", op.operationID)
		case notInSpec && op.call == nil:
			t.Errorf("operationId %q is NOTINSPEC but has no call — add one so validation is ready when the spec publishes", op.operationID)
		case isUnadvertised(op) && op.call == nil:
			t.Errorf("operationId %q is UNADVERTISED but has no call — add one so it is still validated against the spec", op.operationID)
		case !notInSpec && !specOps[op.operationID]:
			t.Errorf("operationId %q is in the coverage table but not in openapi.yaml — stale entry", op.operationID)
		}
	}
}

// TestClientMatchesAPISpec validates that each in-scope client method sends an HTTP
// request that conforms to the OpenAPI spec: correct method, path, query params, and
// request body schema. Client response parsing errors are ignored — only the request
// structure matters.
func TestClientMatchesAPISpec(t *testing.T) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile("openapi.yaml")
	if err != nil {
		t.Fatalf("failed to load openapi.yaml: %v", err)
	}

	var (
		errCh  chan error
		router routers.Router
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, pathParams, routeErr := findRoute(router, r)
		if routeErr != nil {
			errCh <- fmt.Errorf("route not found for %s %s: %v", r.Method, r.URL.Path, routeErr)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "{}")
			return
		}

		input := &openapi3filter.RequestValidationInput{
			Request:    r,
			PathParams: pathParams,
			Route:      route,
			Options: &openapi3filter.Options{
				AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
			},
		}
		errCh <- openapi3filter.ValidateRequest(context.Background(), input)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(struct{}{}); err != nil {
			t.Logf("failed to encode response: %v", err)
		}
	}))
	defer srv.Close()

	doc.Servers = openapi3.Servers{{URL: srv.URL}}
	router, err = gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("failed to create router: %v", err)
	}

	for _, tt := range operations {
		if tt.skip != "" && !isUnadvertised(tt) {
			continue
		}
		t.Run(tt.operationID, func(t *testing.T) {
			errCh = make(chan error, 1)

			c := client.Client{
				Client:  srv.Client(),
				BaseURL: srv.URL,
				Token:   "test-token",
			}
			tt.call(&c) // client errors from status-code checks are intentionally ignored

			if err := <-errCh; err != nil {
				t.Errorf("request validation failed: %v", err)
			}
		})
	}
}
