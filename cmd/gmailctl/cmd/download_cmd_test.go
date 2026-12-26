package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mbrt/gmailctl/internal/engine/filter"
)

func TestWithoutEmptyActions(t *testing.T) {
	empty := filter.Filter{ID: "1", Criteria: filter.Criteria{From: "a"}}
	star := filter.Filter{
		ID:       "2",
		Action:   filter.Actions{Star: true},
		Criteria: filter.Criteria{From: "b"},
	}

	got, skipped := withoutEmptyActions(filter.Filters{empty, star})
	assert.Equal(t, filter.Filters{star}, got)
	assert.Equal(t, 1, skipped)

	got, skipped = withoutEmptyActions(nil)
	assert.Empty(t, got)
	assert.Zero(t, skipped)
}
