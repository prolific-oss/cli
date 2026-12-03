package study_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/prolific-oss/cli/client"
	"github.com/prolific-oss/cli/cmd/study"
	"github.com/prolific-oss/cli/docs/examples"
	"github.com/prolific-oss/cli/mock_client"
	"github.com/prolific-oss/cli/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var studyTemplate = model.CreateStudy{
	Name:                    "My first standard sample",
	InternalName:            "Standard sample",
	Description:             "This is my first standard sample study on the Prolific system.",
	ExternalStudyURL:        "https://eggs-experriment.com?participant={{%PROLIFIC_PID%}}",
	ProlificIDOption:        "url_parameters",
	CompletionCode:          "COMPLE01",
	TotalAvailablePlaces:    10,
	EstimatedCompletionTime: 10,
	MaximumAllowedTime:      10,
	Reward:                  400,
	DeviceCompatibility:     []string{"desktop", "tablet", "mobile"},
	PeripheralRequirements:  []string{"audio", "camera", "download", "microphone"},
	SubmissionsConfig: struct {
		MaxSubmissionsPerParticipant int      `json:"max_submissions_per_participant,omitempty" mapstructure:"max_submissions_per_participant"`
		MaxConcurrentSubmissions     int      `json:"max_concurrent_submissions,omitempty" mapstructure:"max_concurrent_submissions"`
		AutoRejectionCategories      []string `json:"auto_rejection_categories,omitempty" mapstructure:"auto_rejection_categories"`
	}{
		MaxSubmissionsPerParticipant: -1,
		MaxConcurrentSubmissions:     0,
	},
}

var actualStudy = model.Study{
	Name:                    "My first standard sample",
	InternalName:            "Standard sample",
	Desc:                    "This is my first standard sample study on the Prolific system.",
	ExternalStudyURL:        "https://eggs-experriment.com?participant={{%PROLIFIC_PID%}}",
	TotalAvailablePlaces:    10,
	EstimatedCompletionTime: 10,
	MaximumAllowedTime:      10,
	Reward:                  400,
	DeviceCompatibility:     []string{"desktop", "tablet", "mobile"},
}

func TestNewCreateCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	client := mock_client.NewMockAPI(ctrl)

	cmd := study.NewCreateCommand(client, os.Stdout)

	use := "create"
	short := "Creation of studies"

	if cmd.Use != use {
		t.Fatalf("expected use: %s; got %s", use, cmd.Use)
	}

	if cmd.Short != short {
		t.Fatalf("expected use: %s; got %s", short, cmd.Short)
	}
}

func TestCreateCommandHandlesFailureToReadConfig(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	ls := client.ListSubmissionsResponse{}

	c.
		EXPECT().
		CreateStudy(gomock.Eq(studyTemplate)).
		Return(&actualStudy, nil).
		AnyTimes()

	c.
		EXPECT().
		GetSubmissions(gomock.Eq(actualStudy.ID), gomock.Eq(client.DefaultRecordLimit), gomock.Eq(client.DefaultRecordOffset)).
		Return(&ls, nil).
		AnyTimes()

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", "broken-path.json")

	err := cmd.RunE(cmd, nil)
	writer.Flush()

	expected := "error: open broken-path.json: no such file or directory"
	if err.Error() != expected {
		t.Fatalf("expected %s, got %s", expected, err.Error())
	}
}

func TestCreateCommandHandlesFailureToUnmarshalConfig(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	// reward must be float64; a mapping causes Unmarshal to fail
	if _, err = f.WriteString("reward:\n  not: a number\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", f.Name())

	err = cmd.RunE(cmd, nil)
	writer.Flush()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "'reward' expected type 'float64'") {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}

func TestCreateCommandCallsAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	ls := client.ListSubmissionsResponse{}

	c.
		EXPECT().
		CreateStudy(gomock.Eq(studyTemplate)).
		Return(&actualStudy, nil).
		AnyTimes()

	c.
		EXPECT().
		GetSubmissions(gomock.Eq(actualStudy.ID), gomock.Eq(client.DefaultRecordLimit), gomock.Eq(client.DefaultRecordOffset)).
		Return(&ls, nil).
		AnyTimes()

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", "../../docs/examples/standard-sample.json")

	_ = cmd.RunE(cmd, nil)
	writer.Flush()
}

func TestCreateCommandCanPublish(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	ls := client.ListSubmissionsResponse{}
	tsr := client.TransitionStudyResponse{}

	c.
		EXPECT().
		CreateStudy(gomock.Eq(studyTemplate)).
		Return(&actualStudy, nil).
		MaxTimes(1)

	c.
		EXPECT().
		GetSubmissions(gomock.Eq(actualStudy.ID), gomock.Eq(client.DefaultRecordLimit), gomock.Eq(client.DefaultRecordOffset)).
		Return(&ls, nil).
		MaxTimes(1)

	c.
		EXPECT().
		TransitionStudy(gomock.Eq(actualStudy.ID), gomock.Eq(model.TransitionStudyPublish)).
		Return(&tsr, nil).
		MaxTimes(1)

	c.
		EXPECT().
		GetStudy(gomock.Eq(actualStudy.ID)).
		Return(&actualStudy, nil).
		MaxTimes(1)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", "../../docs/examples/standard-sample.json")
	_ = cmd.Flags().Set("publish", "true")
	_ = cmd.RunE(cmd, nil)
	writer.Flush()
}

func TestCommandFailsIfNoPathSpecified(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("publish", "true")
	err := cmd.RunE(cmd, nil)

	if err.Error() != "error: Can only create via a template YAML file at the moment" {
		t.Fatalf("Expected a specific error.")
	}

	writer.Flush()
}

func TestCreateCommandHandlesAnErrorFromTheAPI(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	c.
		EXPECT().
		CreateStudy(gomock.Eq(studyTemplate)).
		Return(nil, fmt.Errorf("Whoopsie daisy")).
		MaxTimes(1)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", "../../docs/examples/standard-sample.json")
	_ = cmd.Flags().Set("publish", "true")
	err := cmd.RunE(cmd, nil)

	if err.Error() != "error: Whoopsie daisy" {
		t.Fatalf("Expected a specific error, got %v", err)
	}
	writer.Flush()
}

func TestCreateCommandCanHandleErrorsWhenGettingStudy(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	ls := client.ListSubmissionsResponse{}
	tsr := client.TransitionStudyResponse{}

	c.
		EXPECT().
		CreateStudy(gomock.Eq(studyTemplate)).
		Return(&actualStudy, nil).
		MaxTimes(1)

	c.
		EXPECT().
		GetSubmissions(gomock.Eq(actualStudy.ID), gomock.Eq(client.DefaultRecordLimit), gomock.Eq(client.DefaultRecordOffset)).
		Return(&ls, nil).
		MaxTimes(1)

	c.
		EXPECT().
		TransitionStudy(gomock.Eq(actualStudy.ID), gomock.Eq(model.TransitionStudyPublish)).
		Return(&tsr, nil).
		MaxTimes(1)

	c.
		EXPECT().
		GetStudy(gomock.Eq(actualStudy.ID)).
		Return(nil, errors.New("could not get study")).
		MaxTimes(1)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", "../../docs/examples/standard-sample.json")
	_ = cmd.Flags().Set("publish", "true")
	err := cmd.RunE(cmd, nil)
	writer.Flush()

	expected := "error: could not get study"
	if err.Error() != expected {
		t.Fatalf("expected %s; got %v", expected, err.Error())
	}
}

func TestCreateCommandCanHandleErrorsWhenPublishing(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	ls := client.ListSubmissionsResponse{}

	c.
		EXPECT().
		CreateStudy(gomock.Eq(studyTemplate)).
		Return(&actualStudy, nil).
		MaxTimes(1)

	c.
		EXPECT().
		GetSubmissions(gomock.Eq(actualStudy.ID), gomock.Eq(client.DefaultRecordLimit), gomock.Eq(client.DefaultRecordOffset)).
		Return(&ls, nil).
		MaxTimes(1)

	c.
		EXPECT().
		TransitionStudy(gomock.Eq(actualStudy.ID), gomock.Eq(model.TransitionStudyPublish)).
		Return(nil, errors.New("could not publish")).
		MaxTimes(1)

	c.
		EXPECT().
		GetStudy(gomock.Eq(actualStudy.ID)).
		Return(&actualStudy, nil).
		MaxTimes(1)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := study.NewCreateCommand(c, writer)
	_ = cmd.Flags().Set("template-path", "../../docs/examples/standard-sample.json")
	_ = cmd.Flags().Set("publish", "true")
	err := cmd.RunE(cmd, nil)
	writer.Flush()

	expected := "error: could not publish"
	if err.Error() != expected {
		t.Fatalf("expected %s; got %v", expected, err.Error())
	}
}

func TestCreateCommandRejectsUnknownKeys(t *testing.T) {
	tests := []struct {
		name     string
		ext      string
		contents string
		wantKeys []string
	}{
		{
			name:     "top-level yaml key",
			ext:      "yaml",
			contents: "name: Study\nexternal_id: abc\n",
			wantKeys: []string{"external_id"},
		},
		{
			name:     "top-level json object",
			ext:      "json",
			contents: `{"name": "Study", "metadata": {"source": "import"}}`,
			wantKeys: []string{"metadata"},
		},
		{
			name:     "several top-level keys",
			ext:      "yaml",
			contents: "name: Study\nexternal_id: abc\nmetadata:\n  source: import\n",
			wantKeys: []string{"external_id", "metadata"},
		},
		{
			name:     "empty object",
			ext:      "yaml",
			contents: "name: Study\nmetadata: {}\n",
			wantKeys: []string{"metadata"},
		},
		{
			name:     "null json value",
			ext:      "json",
			contents: `{"name": "Study", "external_id": null}`,
			wantKeys: []string{"external_id"},
		},
		{
			name:     "empty yaml value",
			ext:      "yml",
			contents: "name: Study\nexternal_id:\n",
			wantKeys: []string{"external_id"},
		},
		{
			name:     "empty object inside a known object",
			ext:      "yaml",
			contents: "name: Study\nsubmissions_config:\n  bogus: {}\n",
			wantKeys: []string{"submissions_config", "bogus"},
		},
		{
			name:     "nested key",
			ext:      "json",
			contents: `{"name": "Study", "filters": [{"filter_id": "age", "selected_range": {"lower": 18}, "colour": "blue"}]}`,
			wantKeys: []string{"colour"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// No CreateStudy expectation: the API must not be called.
			c := mock_client.NewMockAPI(gomock.NewController(t))
			path := filepath.Join(t.TempDir(), "study."+tt.ext)
			require.NoError(t, os.WriteFile(path, []byte(tt.contents), 0o600))

			var b bytes.Buffer
			cmd := study.NewCreateCommand(c, &b)
			require.NoError(t, cmd.Flags().Set("template-path", path))

			err := cmd.RunE(cmd, nil)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "unable to map "+path+" to study model")
			assert.Contains(t, err.Error(), "invalid keys")
			for _, key := range tt.wantKeys {
				assert.Contains(t, err.Error(), key)
			}
			assert.Empty(t, b.String())
		})
	}
}

func TestCreateCommandAcceptsKnownKeysThatAreEmptyOrNull(t *testing.T) {
	c := mock_client.NewMockAPI(gomock.NewController(t))
	// {} and [] decode to empty values rather than nil, but the fields are
	// omitempty, so the API receives the same request body.
	want, err := json.Marshal(model.CreateStudy{Name: "Study"})
	require.NoError(t, err)
	c.EXPECT().CreateStudy(gomock.Any()).DoAndReturn(func(s model.CreateStudy) (*model.Study, error) {
		got, err := json.Marshal(s)
		require.NoError(t, err)
		assert.JSONEq(t, string(want), string(got))
		return &actualStudy, nil
	})
	path := filepath.Join(t.TempDir(), "study.yaml")
	contents := "name: Study\ncompletion_code: null\ndata_collection_metadata: {}\nsubmissions_config: {}\nfilters: []\n"
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))

	cmd := study.NewCreateCommand(c, io.Discard)
	require.NoError(t, cmd.Flags().Set("template-path", path))
	require.NoError(t, cmd.Flags().Set("silent", "true"))

	require.NoError(t, cmd.RunE(cmd, nil))
}

// Every bundled study template, as `prolific template list` lists them, must
// still load now that unknown keys are rejected.
func TestCreateCommandAcceptsEveryExampleStudy(t *testing.T) {
	tested := 0
	for _, tmpl := range examples.Templates() {
		if tmpl.Category != examples.CategoryStudy {
			continue
		}
		tested++

		t.Run(tmpl.Filename, func(t *testing.T) {
			c := mock_client.NewMockAPI(gomock.NewController(t))
			c.EXPECT().CreateStudy(gomock.Any()).Return(&actualStudy, nil)

			cmd := study.NewCreateCommand(c, io.Discard)
			require.NoError(t, cmd.Flags().Set("template-path", filepath.Join("../../docs/examples", tmpl.Filename)))
			require.NoError(t, cmd.Flags().Set("silent", "true"))

			require.NoError(t, cmd.RunE(cmd, nil))
		})
	}
	require.NotZero(t, tested, "no example study templates found")
}
