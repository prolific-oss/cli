package collection_test

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/prolific-oss/cli/client"
	"github.com/prolific-oss/cli/cmd/collection"
	"github.com/prolific-oss/cli/cmd/shared"
	"github.com/prolific-oss/cli/mock_client"
	"github.com/prolific-oss/cli/model"
)

const testDuplicateCollectionID = "550e8400-e29b-41d4-a716-446655440000"

func TestNewDuplicateCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	cmd := collection.NewDuplicateCommand(c, &bytes.Buffer{})

	if use := "duplicate <collection-id>"; cmd.Use != use {
		t.Fatalf("expected use: %s; got %s", use, cmd.Use)
	}
	if short := "Duplicate a collection"; cmd.Short != short {
		t.Fatalf("expected short: %s; got %s", short, cmd.Short)
	}
}

func TestDuplicateCommandRequiresCollectionID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	cmd := collection.NewDuplicateCommand(c, &bytes.Buffer{})
	cmd.SetArgs([]string{})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error when no collection ID is given")
	}
}

func TestDuplicateCommandPrintsTheNewCollectionID(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantName string
	}{
		{name: "leaves naming to the API by default", args: []string{testDuplicateCollectionID}, wantName: ""},
		{name: "sends the name from --name", args: []string{testDuplicateCollectionID, "--name", "Round two"}, wantName: "Round two"},
		{name: "treats a blank --name as no name", args: []string{testDuplicateCollectionID, "--name", "   "}, wantName: ""},
		{name: "trims the name", args: []string{testDuplicateCollectionID, "--name", "  Round two "}, wantName: "Round two"},
		{name: "sends the name from -n", args: []string{testDuplicateCollectionID, "-n", "Round two"}, wantName: "Round two"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			c := mock_client.NewMockAPI(ctrl)

			c.EXPECT().
				DuplicateCollection(testDuplicateCollectionID, tt.wantName).
				Return(&model.Collection{ID: "new-collection-id", Name: "Product feedback (Copy)"}, nil)

			var buf bytes.Buffer
			cmd := collection.NewDuplicateCommand(c, &buf)
			cmd.SetArgs(tt.args)

			if err := cmd.Execute(); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != "new-collection-id" {
				t.Fatalf("expected only the new ID to be printed, got %q", got)
			}
		})
	}
}

func TestDuplicateCommandShowsTheCustomHTMLRefusal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	c.EXPECT().
		DuplicateCollection(testDuplicateCollectionID, "").
		Return(nil, &client.UnrecognizedAPIError{
			StatusCode: http.StatusForbidden,
			Body:       []byte(`{"message":"Custom HTML content blocks are not enabled for this workspace."}`),
		})

	var buf bytes.Buffer
	cmd := collection.NewDuplicateCommand(c, &buf)
	cmd.SetArgs([]string{testDuplicateCollectionID})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), shared.ErrCustomHTMLNotEnabled) {
		t.Fatalf("expected the gate message, got %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected nothing printed on failure, got %q", buf.String())
	}
}

func TestDuplicateCommandReturnsOtherErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	c.EXPECT().
		DuplicateCollection(testDuplicateCollectionID, "").
		Return(nil, errors.New("collection not found"))

	cmd := collection.NewDuplicateCommand(c, &bytes.Buffer{})
	cmd.SetArgs([]string{testDuplicateCollectionID})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()
	if err == nil || err.Error() != "error: collection not found" {
		t.Fatalf("expected the API error, got %v", err)
	}
}

func TestDuplicateCommandRejectsExtraArguments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	cmd := collection.NewDuplicateCommand(c, &bytes.Buffer{})
	cmd.SetArgs([]string{testDuplicateCollectionID, "another-id"})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error when more than one collection ID is given")
	}
}

func TestDuplicateCommandFeatureNotEnabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	c.EXPECT().
		DuplicateCollection(testDuplicateCollectionID, "").
		Return(nil, errors.New("request failed: you do not currently have permission to access this feature"))

	cmd := collection.NewDuplicateCommand(c, &bytes.Buffer{})
	cmd.SetArgs([]string{testDuplicateCollectionID})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error for feature-not-enabled, got: %v", err)
	}
}
