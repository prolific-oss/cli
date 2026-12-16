package taskbuilder_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/prolific-oss/cli/client"
	"github.com/prolific-oss/cli/cmd/taskbuilder"
	"github.com/prolific-oss/cli/mock_client"
)

func TestNewBatchDuplicateCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	cmd := taskbuilder.NewBatchDuplicateCommand(c, &bytes.Buffer{})

	if use := "duplicate"; cmd.Use != use {
		t.Fatalf("expected use: %s; got %s", use, cmd.Use)
	}
	if short := "Duplicate a batch"; cmd.Short != short {
		t.Fatalf("expected short: %s; got %s", short, cmd.Short)
	}
}

func TestBatchDuplicateCommandRequiresBatchID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	cmd := taskbuilder.NewBatchDuplicateCommand(c, &bytes.Buffer{})
	cmd.SetArgs([]string{})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error when no batch ID is given")
	}
}

func TestBatchDuplicateCommandPrintsTheNewBatchID(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		wantName       string
		wantNewDataset bool
	}{
		{name: "leaves naming to the API and keeps the dataset by default", args: []string{"-b", testBatchUUID}},
		{name: "sends the name", args: []string{"-b", testBatchUUID, "--name", "Round two"}, wantName: "Round two"},
		{name: "treats a blank --name as no name", args: []string{"-b", testBatchUUID, "--name", "   "}},
		{name: "trims the name", args: []string{"-b", testBatchUUID, "--name", "  Round two "}, wantName: "Round two"},
		{name: "can drop the dataset", args: []string{"-b", testBatchUUID, "--upload-new-dataset"}, wantNewDataset: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			c := mock_client.NewMockAPI(ctrl)

			c.EXPECT().
				DuplicateAITaskBuilderBatch(testBatchUUID, tt.wantName, tt.wantNewDataset).
				Return(&client.CreateAITaskBuilderBatchResponse{ID: "new-batch-id"}, nil)

			var buf bytes.Buffer
			cmd := taskbuilder.NewBatchDuplicateCommand(c, &buf)
			cmd.SetArgs(tt.args)

			if err := cmd.Execute(); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != "new-batch-id" {
				t.Fatalf("expected only the new ID to be printed, got %q", got)
			}
		})
	}
}

func TestBatchDuplicateCommandReturnsAPIErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	c.EXPECT().
		DuplicateAITaskBuilderBatch(testBatchUUID, "", false).
		Return(nil, errors.New("A review batch cannot be duplicated."))

	var buf bytes.Buffer
	cmd := taskbuilder.NewBatchDuplicateCommand(c, &buf)
	cmd.SetArgs([]string{"-b", testBatchUUID})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()
	if err == nil || err.Error() != "error: A review batch cannot be duplicated." {
		t.Fatalf("expected the API error, got %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected nothing printed on failure, got %q", buf.String())
	}
}
