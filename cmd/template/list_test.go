package template

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListCommand(t *testing.T) {
	var b bytes.Buffer

	cmd := NewListCommand(&b)
	err := cmd.Execute()

	assert.NoError(t, err)

	output := b.String()
	assert.Contains(t, output, "ID")
	assert.Contains(t, output, "Category")
	assert.Contains(t, output, "Format")
	assert.Contains(t, output, "standard-sample")
	assert.Contains(t, output, "collection")
	assert.Contains(t, output, "study")
}
