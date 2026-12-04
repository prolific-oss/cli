package collection_test

import (
	"bufio"
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/prolific-oss/cli/client"
	"github.com/prolific-oss/cli/cmd/collection"
	"github.com/prolific-oss/cli/cmd/shared"
	"github.com/prolific-oss/cli/mock_client"
	"github.com/prolific-oss/cli/model"
)

const testUpdateCollectionID = "550e8400-e29b-41d4-a716-446655440000"

func TestNewUpdateCommand(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	cmd := collection.NewUpdateCommand(c, os.Stdout)

	use := "update <collection-id>"
	short := "Update a collection"

	if cmd.Use != use {
		t.Fatalf("expected use: %s; got %s", use, cmd.Use)
	}

	if cmd.Short != short {
		t.Fatalf("expected short: %s; got %s", short, cmd.Short)
	}
}

func TestUpdateCollection(t *testing.T) {
	collectionID := testUpdateCollectionID
	pageID := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

	tests := []struct {
		name            string
		args            []string
		configContent   string
		configExt       string
		expectedPayload model.UpdateCollection
		mockReturn      *model.Collection
		mockError       error
		expectedOutput  string
		expectedError   string
		skipMock        bool
	}{
		{
			name:      "empty collection_items array should fail",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Updated Collection Name
collection_items: []
`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "at least one collection item must be provided",
			skipMock:       true,
		},
		{
			name:      "successful update with pages and instructions",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Collection With Pages
collection_items:
  - id: "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
    order: 0
    page_items:
      - type: free_text
        description: "What is your name?"
        order: 0
  - order: 1
    page_items:
      - type: multiple_choice
        description: "How satisfied are you?"
        order: 0
        answer_limit: 1
        options:
          - label: Very Satisfied
            value: "5"
          - label: Satisfied
            value: "4"
`,
			expectedPayload: model.UpdateCollection{
				Name: "Collection With Pages",
				CollectionItems: []model.Page{
					{
						BaseEntity: model.BaseEntity{ID: pageID},
						Order:      0,
						PageItems: []model.PageInstruction{
							{
								Type:        model.InstructionTypeFreeText,
								Description: "What is your name?",
								Order:       0,
							},
						},
					},
					{
						Order: 1,
						PageItems: []model.PageInstruction{
							{
								Type:        model.InstructionTypeMultipleChoice,
								Description: "How satisfied are you?",
								Order:       0,
								AnswerLimit: 1,
								Options: []model.MultipleChoiceOption{
									{Label: "Very Satisfied", Value: "5"},
									{Label: "Satisfied", Value: "4"},
								},
							},
						},
					},
				},
			},
			mockReturn: &model.Collection{
				ID:        collectionID,
				Name:      "Collection With Pages",
				CreatedAt: time.Now(),
				CreatedBy: "user123",
				ItemCount: 2,
			},
			mockError: nil,
			expectedOutput: `Collection updated successfully
ID: 550e8400-e29b-41d4-a716-446655440000
Name: Collection With Pages
`,
			expectedError: "",
		},
		{
			name:      "successful update with JSON config",
			args:      []string{collectionID},
			configExt: ".json",
			configContent: `{
  "name": "JSON Updated Collection",
  "collection_items": [
    {
      "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "order": 0,
      "page_items": [
        {
          "type": "free_text",
          "description": "Enter your feedback",
          "order": 0
        }
      ]
    }
  ]
}`,
			expectedPayload: model.UpdateCollection{
				Name: "JSON Updated Collection",
				CollectionItems: []model.Page{
					{
						BaseEntity: model.BaseEntity{ID: pageID},
						Order:      0,
						PageItems: []model.PageInstruction{
							{
								Type:        model.InstructionTypeFreeText,
								Description: "Enter your feedback",
								Order:       0,
							},
						},
					},
				},
			},
			mockReturn: &model.Collection{
				ID:        collectionID,
				Name:      "JSON Updated Collection",
				CreatedAt: time.Now(),
				CreatedBy: "user123",
				ItemCount: 1,
			},
			mockError: nil,
			expectedOutput: `Collection updated successfully
ID: 550e8400-e29b-41d4-a716-446655440000
Name: JSON Updated Collection
`,
			expectedError: "",
		},
		{
			name:      "successful update with collection description field",
			args:      []string{collectionID},
			configExt: ".json",
			configContent: `{
  "name": "Collection With Description",
  "description": "This is a test collection description",
  "collection_items": [
    {
      "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "order": 0,
      "page_items": [
        {
          "type": "free_text",
          "description": "Enter your feedback",
          "order": 0
        }
      ]
    }
  ]
}`,
			expectedPayload: model.UpdateCollection{
				Name:        "Collection With Description",
				Description: "This is a test collection description",
				CollectionItems: []model.Page{
					{
						BaseEntity: model.BaseEntity{ID: pageID},
						Order:      0,
						PageItems: []model.PageInstruction{
							{
								Type:        model.InstructionTypeFreeText,
								Description: "Enter your feedback",
								Order:       0,
							},
						},
					},
				},
			},
			mockReturn: &model.Collection{
				ID:        collectionID,
				Name:      "Collection With Description",
				CreatedAt: time.Now(),
				CreatedBy: "user123",
				ItemCount: 1,
			},
			mockError: nil,
			expectedOutput: `Collection updated successfully
ID: 550e8400-e29b-41d4-a716-446655440000
Name: Collection With Description
`,
			expectedError: "",
		},
		{
			name:           "missing collection ID",
			args:           []string{},
			configContent:  "",
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "accepts 1 arg(s), received 0",
			skipMock:       true,
		},
		{
			name:      "missing name in config",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `collection_items: []
`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "name is required",
			skipMock:       true,
		},
		{
			name:      "missing items in config",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Test Collection
`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "at least one collection item must be provided",
			skipMock:       true,
		},
		{
			name:      "page with empty page_items array",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Test Collection
collection_items:
  - order: 0
    page_items: []
`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "page at index 0: each page must have at least one item in page_items",
			skipMock:       true,
		},
		{
			name:      "multiple pages with second page having empty page_items",
			args:      []string{collectionID},
			configExt: ".json",
			configContent: `{
  "name": "Test Collection",
  "collection_items": [
    {
      "order": 0,
      "page_items": [
        {
          "type": "free_text",
          "description": "Valid page",
          "order": 0
        }
      ]
    },
    {
      "order": 1,
      "page_items": []
    }
  ]
}`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "page at index 1: each page must have at least one item in page_items",
			skipMock:       true,
		},
		{
			name:           "empty config file",
			args:           []string{collectionID},
			configExt:      ".yaml",
			configContent:  ``,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "name is required",
			skipMock:       true,
		},
		{
			name:      "api error - not found",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Test Collection
collection_items:
  - order: 0
    page_items:
      - type: free_text
        description: "Valid page"
        order: 0
`,
			expectedPayload: model.UpdateCollection{
				Name: "Test Collection",
				CollectionItems: []model.Page{
					{
						Order: 0,
						PageItems: []model.PageInstruction{
							{
								Type:        model.InstructionTypeFreeText,
								Description: "Valid page",
								Order:       0,
							},
						},
					},
				},
			},
			mockReturn:     nil,
			mockError:      errors.New("request failed with status 404: collection not found"),
			expectedOutput: "",
			expectedError:  "request failed with status 404: collection not found",
		},
		{
			name:      "api error - service unavailable",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Test Collection
collection_items:
  - order: 0
    page_items:
      - type: free_text
        description: "Valid page"
        order: 0
`,
			expectedPayload: model.UpdateCollection{
				Name: "Test Collection",
				CollectionItems: []model.Page{
					{
						Order: 0,
						PageItems: []model.PageInstruction{
							{
								Type:        model.InstructionTypeFreeText,
								Description: "Valid page",
								Order:       0,
							},
						},
					},
				},
			},
			mockReturn:     nil,
			mockError:      errors.New("request failed with status 502: service unavailable"),
			expectedOutput: "",
			expectedError:  "request failed with status 502: service unavailable",
		},
		{
			name:      "unknown field in YAML config",
			args:      []string{collectionID},
			configExt: ".yaml",
			configContent: `name: Test Collection
collection_items:
  - order: 0
    page_items:
      - type: free_text
        description: "Valid page"
        order: 0
unknown_field: "should cause error"
`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "unable to unmarshal config file: decoding failed due to the following error(s):\n\n'model.UpdateCollection' has invalid keys: unknown_field",
			skipMock:       true,
		},
		{
			name:      "unknown field in JSON config",
			args:      []string{collectionID},
			configExt: ".json",
			configContent: `{
  "name": "Test Collection",
  "collection_items": [
    {
      "order": 0,
      "page_items": [
        {
          "type": "free_text",
          "description": "Valid page",
          "order": 0
        }
      ]
    }
  ],
  "unknown_field": "should cause error"
}`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  "unable to unmarshal config file: decoding failed due to the following error(s):\n\n'model.UpdateCollection' has invalid keys: unknown_field",
			skipMock:       true,
		},
		{
			name:      "unsupported config file format",
			args:      []string{collectionID},
			configExt: ".txt",
			configContent: `name: Test Collection
collection_items:
  - order: 0
    page_items:
      - type: free_text
        description: "Valid page"
        order: 0
`,
			mockReturn:     nil,
			mockError:      nil,
			expectedOutput: "",
			expectedError:  `unable to read config file: Unsupported Config Type "txt"`,
			skipMock:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			c := mock_client.NewMockAPI(ctrl)

			var configFile string
			if tt.configExt != "" {
				configFile = createTempConfigFile(t, tt.configContent, tt.configExt)
			}

			// Only expect API call if we have valid args and config
			if !tt.skipMock && len(tt.args) > 0 && tt.configExt != "" {
				c.EXPECT().
					UpdateCollection(tt.args[0], gomock.Eq(tt.expectedPayload)).
					Return(tt.mockReturn, tt.mockError).
					Times(1)
			}

			var b bytes.Buffer
			writer := bufio.NewWriter(&b)

			cmd := collection.NewUpdateCommand(c, writer)

			var err error
			if len(tt.args) == 0 {
				cmd.SetArgs(tt.args)
				err = cmd.Execute()
			} else if tt.configExt != "" {
				cmd.SetArgs(append(tt.args, "-t", configFile))
				err = cmd.Execute()
			} else {
				cmd.SetArgs(tt.args)
				err = cmd.Execute()
			}
			writer.Flush()

			if tt.expectedError != "" {
				if err == nil {
					t.Fatalf("expected error '%s', got nil", tt.expectedError)
				}
				if err.Error() != tt.expectedError {
					t.Fatalf("expected error '%s', got '%s'", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}

			actual := b.String()
			if actual != tt.expectedOutput {
				t.Fatalf("expected output:\n'%s'\n\ngot:\n'%s'", tt.expectedOutput, actual)
			}
		})
	}
}

func TestUpdateCollectionReportsCustomHTMLGate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	configFile := createTempConfigFile(t, `name: Test Collection
collection_items:
  - order: 0
    page_items:
      - type: free_text
        description: "Valid page"
        order: 0
`, ".yaml")

	c.EXPECT().
		UpdateCollection(testUpdateCollectionID, gomock.Any()).
		Return(nil, &client.UnrecognizedAPIError{
			StatusCode: http.StatusForbidden,
			Body:       []byte(`{"message":"Custom HTML content blocks are not enabled for this workspace."}`),
		})

	var b bytes.Buffer
	cmd := collection.NewUpdateCommand(c, bufio.NewWriter(&b))
	cmd.SetArgs([]string{testUpdateCollectionID, "-t", configFile})
	err := cmd.Execute()
	if err == nil || err.Error() != shared.ErrCustomHTMLNotEnabled {
		t.Fatalf("expected the gate message, got %v", err)
	}
}

func TestUpdateCollectionRejectsHTMLFileOnOtherType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	configFile := createTempConfigFile(t, `name: Test Collection
collection_items:
  - order: 0
    page_items:
      - type: rich_text
        order: 0
        content: "<p>Hello</p>"
        html_file: page.html
`, ".yaml")

	var b bytes.Buffer
	cmd := collection.NewUpdateCommand(c, bufio.NewWriter(&b))
	cmd.SetArgs([]string{testUpdateCollectionID, "-t", configFile})
	err := cmd.Execute()
	if err == nil || err.Error() != "page at index 0, item at index 0: html_file is only valid on custom_html items" {
		t.Fatalf("expected html_file error, got %v", err)
	}
}

func TestUpdateCollectionMissingConfigFlag(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := collection.NewUpdateCommand(c, writer)
	cmd.SetArgs([]string{"collection-id-123"})
	err := cmd.Execute()
	writer.Flush()

	expectedError := `required flag(s) "template-path" not set`
	if err == nil {
		t.Fatalf("expected error '%s', got nil", expectedError)
	}
	if err.Error() != expectedError {
		t.Fatalf("expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestUpdateCollectionInvalidConfigFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := collection.NewUpdateCommand(c, writer)
	cmd.SetArgs([]string{"collection-id-123", "-t", "/nonexistent/path/config.yaml"})
	err := cmd.Execute()
	writer.Flush()

	if err == nil {
		t.Fatal("expected error for nonexistent config file, got nil")
	}
}

func TestUpdateCollectionExactPayload(t *testing.T) {
	collectionID := testUpdateCollectionID
	pageID := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	configContent := `{
  "name": "Exact Payload Test",
  "collection_items": [
    {
      "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "order": 0,
      "page_items": [
        {
          "type": "free_text",
          "description": "Enter your feedback",
          "order": 0,
          "placeholder_text_input": "Type here..."
        },
        {
          "type": "multiple_choice",
          "description": "Rate your experience",
          "order": 1,
          "answer_limit": 1,
          "options": [
            {"label": "Good", "value": "good"},
            {"label": "Bad", "value": "bad"}
          ]
        }
      ]
    }
  ]
}`

	expectedPayload := model.UpdateCollection{
		Name: "Exact Payload Test",
		CollectionItems: []model.Page{
			{
				BaseEntity: model.BaseEntity{
					ID: pageID,
				},
				Order: 0,
				PageItems: []model.PageInstruction{
					{
						Type:                 model.InstructionTypeFreeText,
						Description:          "Enter your feedback",
						Order:                0,
						PlaceholderTextInput: "Type here...",
					},
					{
						Type:        model.InstructionTypeMultipleChoice,
						Description: "Rate your experience",
						Order:       1,
						AnswerLimit: 1,
						Options: []model.MultipleChoiceOption{
							{Label: "Good", Value: "good"},
							{Label: "Bad", Value: "bad"},
						},
					},
				},
			},
		},
	}

	c.EXPECT().
		UpdateCollection(collectionID, gomock.Eq(expectedPayload)).
		Return(&model.Collection{
			ID:        collectionID,
			Name:      "Exact Payload Test",
			CreatedAt: time.Now(),
			CreatedBy: "user123",
			ItemCount: 1,
		}, nil).
		Times(1)

	configFile := createTempConfigFile(t, configContent, ".json")

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := collection.NewUpdateCommand(c, writer)
	cmd.SetArgs([]string{collectionID, "-t", configFile})
	err := cmd.Execute()
	writer.Flush()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedOutput := `Collection updated successfully
ID: 550e8400-e29b-41d4-a716-446655440000
Name: Exact Payload Test
`
	actual := b.String()
	if actual != expectedOutput {
		t.Fatalf("expected output:\n'%s'\n\ngot:\n'%s'", expectedOutput, actual)
	}
}

func TestUpdateCollectionPassesThroughContentFormat(t *testing.T) {
	collectionID := testCollectionID

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	configContent := `{
  "name": "Test Collection",
  "collection_items": [
    {
      "order": 0,
      "page_items": [
        {
          "type": "rich_text",
          "content": "# Welcome",
          "content_format": "markdown",
          "order": 0
        }
      ]
    }
  ]
}`

	expectedPayload := model.UpdateCollection{
		Name: "Test Collection",
		CollectionItems: []model.Page{
			{
				Order: 0,
				PageItems: []model.PageInstruction{
					{
						Type:          model.ContentBlockTypeRichText,
						Content:       "# Welcome",
						ContentFormat: model.ContentFormatMarkdown,
						Order:         0,
					},
				},
			},
		},
	}

	c.EXPECT().
		UpdateCollection(collectionID, gomock.Eq(expectedPayload)).
		Return(&model.Collection{
			ID:        collectionID,
			Name:      "Test Collection",
			CreatedAt: time.Now(),
			CreatedBy: "user123",
			ItemCount: 1,
		}, nil).
		Times(1)

	configFile := createTempConfigFile(t, configContent, ".json")

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := collection.NewUpdateCommand(c, writer)
	cmd.SetArgs([]string{collectionID, "-t", configFile})
	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func createTempConfigFile(t *testing.T, content string, ext string) string {
	t.Helper()

	tmpFile, err := os.CreateTemp("", "collection-config-*"+ext)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}

	if err := tmpFile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	t.Cleanup(func() {
		os.Remove(tmpFile.Name())
	})

	return tmpFile.Name()
}

func TestUpdateCollectionWithExclusiveOptionMultiSelect(t *testing.T) {
	collectionID := testUpdateCollectionID

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	configContent := `{
  "name": "Collection With Exclusive Options",
  "collection_items": [
    {
      "order": 0,
      "page_items": [
        {
          "type": "multiple_choice",
          "description": "Select all medications you are taking.",
          "order": 0,
          "answer_limit": -1,
          "options": [
            {"label": "Aspirin", "value": "aspirin"},
            {"label": "Ibuprofen", "value": "ibuprofen"},
            {"label": "None of the above", "value": "none", "exclusive": true}
          ]
        }
      ]
    }
  ]
}`

	expectedPayload := model.UpdateCollection{
		Name: "Collection With Exclusive Options",
		CollectionItems: []model.Page{
			{
				Order: 0,
				PageItems: []model.PageInstruction{
					{
						Type:        model.InstructionTypeMultipleChoice,
						Description: "Select all medications you are taking.",
						Order:       0,
						AnswerLimit: -1,
						Options: []model.MultipleChoiceOption{
							{Label: "Aspirin", Value: "aspirin"},
							{Label: "Ibuprofen", Value: "ibuprofen"},
							{Label: "None of the above", Value: "none", Exclusive: true},
						},
					},
				},
			},
		},
	}

	c.EXPECT().
		UpdateCollection(collectionID, gomock.Eq(expectedPayload)).
		Return(&model.Collection{
			ID:        collectionID,
			Name:      "Collection With Exclusive Options",
			CreatedAt: time.Now(),
			CreatedBy: "user123",
			ItemCount: 1,
		}, nil).
		Times(1)

	configFile := createTempConfigFile(t, configContent, ".json")

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)

	cmd := collection.NewUpdateCommand(c, writer)
	cmd.SetArgs([]string{collectionID, "-t", configFile})
	err := cmd.Execute()
	writer.Flush()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateCollectionLoadsCustomHTMLFile(t *testing.T) {
	collectionID := testUpdateCollectionID
	tests := []struct {
		name    string
		htmlDir bool
		blockID string
		html    string
	}{
		{
			name:    "file next to the template",
			blockID: "11111111-1111-4111-8111-111111111111",
			html:    "<h1>Course</h1>",
		},
		{
			name:    "file in html-dir",
			htmlDir: true,
			html:    "<h1>Updated from the html-dir</h1>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			c := mock_client.NewMockAPI(ctrl)

			root := t.TempDir()
			templateDir := filepath.Join(root, "templates")
			htmlDir := filepath.Join(root, "course-pages")
			if err := os.Mkdir(templateDir, 0700); err != nil {
				t.Fatalf("failed to make directory: %s", err)
			}
			fileDir := templateDir
			if tt.htmlDir {
				if err := os.Mkdir(htmlDir, 0700); err != nil {
					t.Fatalf("failed to make directory: %s", err)
				}
				fileDir = htmlDir
			}
			if err := os.WriteFile(filepath.Join(fileDir, "course.html"), []byte(tt.html), 0600); err != nil {
				t.Fatalf("failed to write html file: %s", err)
			}

			idLine := ""
			if tt.blockID != "" {
				idLine = "        id: " + tt.blockID + "\n"
			}
			configFile := filepath.Join(templateDir, "collection.yaml")
			configContent := `name: Custom HTML Collection
collection_items:
  - order: 0
    page_items:
      - type: custom_html
        order: 0
` + idLine + `        html_file: course.html
`
			if err := os.WriteFile(configFile, []byte(configContent), 0600); err != nil {
				t.Fatalf("failed to write template: %s", err)
			}

			var capturedPayload model.UpdateCollection
			c.EXPECT().
				UpdateCollection(collectionID, gomock.Any()).
				DoAndReturn(func(_ string, payload model.UpdateCollection) (*model.Collection, error) {
					capturedPayload = payload
					return &model.Collection{
						ID:        collectionID,
						Name:      payload.Name,
						CreatedAt: time.Now(),
						CreatedBy: "user123",
						ItemCount: 1,
					}, nil
				})

			args := []string{collectionID, "-t", configFile}
			if tt.htmlDir {
				args = append(args, "--html-dir", htmlDir)
			}

			var b bytes.Buffer
			cmd := collection.NewUpdateCommand(c, bufio.NewWriter(&b))
			cmd.SetArgs(args)
			if err := cmd.Execute(); err != nil {
				t.Fatalf("expected no error; got %s", err)
			}

			if len(capturedPayload.CollectionItems) != 1 || len(capturedPayload.CollectionItems[0].PageItems) != 1 {
				t.Fatalf("expected one custom_html item, got %#v", capturedPayload.CollectionItems)
			}
			item := capturedPayload.CollectionItems[0].PageItems[0]
			if item.ID != tt.blockID {
				t.Fatalf("expected block id %q, got %q", tt.blockID, item.ID)
			}
			if item.HTMLContent != tt.html {
				t.Fatalf("expected HTMLContent %q, got %q", tt.html, item.HTMLContent)
			}
			if item.HTMLFile != "" {
				t.Fatalf("expected HTMLFile to be empty, got %q", item.HTMLFile)
			}
		})
	}
}

func TestUpdateCollectionRejectsBothCustomHTMLSources(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	c := mock_client.NewMockAPI(ctrl)

	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "collection.yaml")
	configContent := `name: Custom HTML Collection
collection_items:
  - order: 3
    page_items:
      - type: custom_html
        order: 5
        html_file: course.html
        html_content: "<h1>Inline</h1>"
`
	if err := os.WriteFile(configFile, []byte(configContent), 0600); err != nil {
		t.Fatalf("failed to write template: %s", err)
	}

	cmd := collection.NewUpdateCommand(c, os.Stdout)
	cmd.SetArgs([]string{testUpdateCollectionID, "-t", configFile})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), shared.ErrCustomHTMLBothSources) {
		t.Fatalf("expected both-sources error, got %s", err)
	}
	if !strings.Contains(err.Error(), "page at index 0, item at index 0") {
		t.Fatalf("expected error to name the page and item index, got %s", err)
	}
}
