package synchronizer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	// "github.com/ulibaysya/casenya/internal/modules/itemtag"
)

func NormalizeSQL(sql string) string {
	sql = strings.TrimSpace(sql)
	sql = strings.Join(strings.Fields(sql), " ")
	sql = strings.ReplaceAll(sql, " ,", ",")
	sql = strings.ReplaceAll(sql, ", ", ",")
	return sql
}

func TestBuildTagsValues(t *testing.T) {
	r := require.New(t)

	tests := []struct {
		name   string
		tags   []item.Tag
		values string
		args   []any
	}{
		{
			name: "FirstKeyOneValue",
			tags: []item.Tag{
				{
					Key:    "k1",
					Values: []string{"v1"},
				},
			},
			values: "VALUES ($1, $2)",
			args:   []any{"k1", "v1"},
		},
		{
			name: "FirstKeyMultipleValues",
			tags: []item.Tag{
				{
					Key:    "k1",
					Values: []string{"v1", "v2", "v3", "v4", "v5", "v6"},
				},
			},
			values: "VALUES ($1, $2), ($1, $3), ($1, $4), ($1, $5), ($1, $6), ($1, $7)",
			args:   []any{"k1", "v1", "v2", "v3", "v4", "v5", "v6"},
		},
		{
			name: "MultipleKeysOneValue",
			tags: []item.Tag{
				{
					Key:    "k1",
					Values: []string{"v1"},
				},
				{
					Key:    "k2",
					Values: []string{"v1"},
				},
				{
					Key:    "k3",
					Values: []string{"v1"},
				},
				{
					Key:    "k4",
					Values: []string{"v1"},
				},
				{
					Key:    "k5",
					Values: []string{"v1"},
				},
			},
			values: "VALUES ($1, $2), ($3, $4), ($5, $6), ($7, $8), ($9, $10)",
			args:   []any{"k1", "v1", "k2", "v1", "k3", "v1", "k4", "v1", "k5", "v1"},
		},
		{
			name: "MultipleKeysMultipleValues",
			tags: []item.Tag{
				{
					Key:    "k1",
					Values: []string{"v1"},
				},
				{
					Key:    "k2",
					Values: []string{"v1", "v2", "v3", "v4", "v5", "v6"},
				},
				{
					Key:    "k3",
					Values: []string{"v1", "v2", "v3", "v4", "v5", "v6"},
				},
				{
					Key:    "k4",
					Values: []string{"v1", "v2", "v3", "v4", "v5", "v6"},
				},
				{
					Key:    "k5",
					Values: []string{"v1", "v2", "v3", "v4", "v5", "v6"},
				},
			},
			values: `
				VALUES 
				($1, $2), 
				($3, $4), ($3, $5), ($3, $6), ($3, $7), ($3, $8), ($3, $9),
				($10, $11), ($10, $12), ($10, $13), ($10, $14), ($10, $15), ($10, $16),
				($17, $18), ($17, $19), ($17, $20), ($17, $21), ($17, $22), ($17, $23),
				($24, $25), ($24, $26), ($24, $27), ($24, $28), ($24, $29), ($24, $30)
			`,
			args: []any{
				"k1", "v1",
				"k2", "v1", "v2", "v3", "v4", "v5", "v6",
				"k3", "v1", "v2", "v3", "v4", "v5", "v6",
				"k4", "v1", "v2", "v3", "v4", "v5", "v6",
				"k5", "v1", "v2", "v3", "v4", "v5", "v6",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotValues, gotArgs := buildTagsValues(test.tags)

			// t.Logf("\ntest values: %v\ntest values normalized: %v\ngot values: %v\ngot values normalized: %v\n", test.values, NormalizeSQL(test.values), gotValues, NormalizeSQL(gotValues))

			r.Equal(NormalizeSQL(test.values), NormalizeSQL(gotValues), "sql values")
			r.Equal(test.args, gotArgs, "arguments")
		})
	}
}

// func TestBuildTagsValuesInsertSQL(t *testing.T) {
// 	sql, args := buildTagsValuesInsertSQL([]item.Tag{
// 		{
// 			Key:    string(itemtag.KeyWear),
// 			Values: []string{string(itemtag.WearFN), string(itemtag.WearBS), string(itemtag.WearFT)},
// 		},
// 		{
// 			Key:    string(itemtag.KeyGlovesType),
// 			Values: []string{"driving", "winter", "boxing"},
// 		},
// 		{
// 			Key:    string(itemtag.KeyCategory),
// 			Values: []string{string(itemtag.CategoryGloves), string(itemtag.CategoryKnife)},
// 		},
// 	})
// 	t.Log(sql, args)
// }
//
// func TestBuildTagsRelationsInsertSQL(t *testing.T) {
// 	sql, args := buildTagsRealtionsInsertSQL(1235, []item.Tag{
// 		{
// 			Key:    string(itemtag.KeyWear),
// 			Values: []string{string(itemtag.WearFN), string(itemtag.WearBS), string(itemtag.WearFT)},
// 		},
// 		{
// 			Key:    string(itemtag.KeyGlovesType),
// 			Values: []string{"driving", "winter", "boxing"},
// 		},
// 		{
// 			Key:    string(itemtag.KeyCategory),
// 			Values: []string{string(itemtag.CategoryGloves), string(itemtag.CategoryKnife)},
// 		},
// 	})
// 	t.Log(sql, args)
// }
