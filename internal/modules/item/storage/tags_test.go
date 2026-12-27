package storage

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
)

func TestBuildTagsSQLValues(t *testing.T) {
	r := require.New(t)

	tests := []struct {
		name   string
		tags   []item.Tag
		values string
		args   []any
	}{
		{
			name: "OneKey",
			tags: []item.Tag{
				{
					Key:   "k1",
					Value: "v1",
				},
			},
			values: "VALUES ($1, $2)",
			args:   []any{"k1", "v1"},
		},
		{
			name: "MultipleKeys",
			tags: []item.Tag{
				{
					Key:   "k1",
					Value: "v1",
				},
				{
					Key:   "k2",
					Value: "v1",
				},
				{
					Key:   "k3",
					Value: "v1",
				},
				{
					Key:   "k4",
					Value: "v1",
				},
				{
					Key:   "k5",
					Value: "v1",
				},
			},
			values: "VALUES ($1, $2), ($3, $4), ($5, $6), ($7, $8), ($9, $10)",
			args:   []any{"k1", "v1", "k2", "v1", "k3", "v1", "k4", "v1", "k5", "v1"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotValues, gotArgs := buildTagsSQLValues(test.tags)

			r.Equal(normalizeSQL(test.values), normalizeSQL(gotValues), "sql values")
			r.Equal(test.args, gotArgs, "arguments")
		})
	}
}
