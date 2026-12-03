package examples

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTemplates(t *testing.T) {
	templates := Templates()

	assert.NotEmpty(t, templates)

	ids := make(map[string]bool)
	for _, tmpl := range templates {
		ids[tmpl.ID+"."+tmpl.Format] = true
		assert.NotEmpty(t, tmpl.ID)
		assert.NotEmpty(t, tmpl.Filename)
		assert.NotEmpty(t, tmpl.Category)
		assert.Contains(t, []string{"study", "collection"}, tmpl.Category)
		assert.Contains(t, []string{"json", "yaml"}, tmpl.Format)
	}

	assert.True(t, ids["standard-sample.json"])
	assert.True(t, ids["collection.json"])
	assert.True(t, ids["collection.yaml"])
}

func TestTemplatesExcludesBatchInstructions(t *testing.T) {
	templates := Templates()

	for _, tmpl := range templates {
		assert.NotEqual(t, "batch-instructions", tmpl.ID)
	}
}

func TestCategorise(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{"standard-sample", "study"},
		{"standard-sample-taskbuilder", "study"},
		{"minimal-study", "study"},
		{"multi-submission-study", "study"},
		{"multiple-participant-groups-either-or", "study"},
		{"study-with-filters", "study"},
		{"star-trek", "study"},
		{"star-wars", "study"},
		{"collection", "collection"},
		{"batch-instructions", ""},
		{"taskbuilder-model-evaluation", ""},
		{"credentials", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, Categorise(tt.name))
		})
	}
}
