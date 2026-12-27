package item

import (
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExternalItem_IDGen(t *testing.T) {
	r := require.New(t)
	eightZero := []byte{0, 0, 0, 0, 0, 0, 0, 0}

	tests := []struct {
		name         string
		externalItem ExternalItem
		id           func() []byte
	}{
		{
			name:         "EmptyItem",
			externalItem: ExternalItem{},
			id: func() (bytes []byte) {
				for range 3 {
					bytes = append(bytes, eightZero...)
				}
				return
			},
		},
		{
			name: "OnlyName",
			externalItem: ExternalItem{
				Name: "name",
			},
			id: func() (bytes []byte) {
				bytes = binary.LittleEndian.AppendUint64(bytes, 4)
				bytes = append(bytes, []byte("name")...)
				for range 2 {
					bytes = append(bytes, eightZero...)
				}
				return
			},
		},
		{
			name: "OnlyImageURL",
			externalItem: ExternalItem{
				ImageURL: "url",
			},
			id: func() (bytes []byte) {
				bytes = append(bytes, eightZero...)
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				bytes = append(bytes, []byte("url")...)
				bytes = append(bytes, eightZero...)
				return
			},
		},
		{
			name: "NameAndImageURL",
			externalItem: ExternalItem{
				Name:     "name",
				ImageURL: "url",
			},
			id: func() (bytes []byte) {
				bytes = binary.LittleEndian.AppendUint64(bytes, 4)
				bytes = append(bytes, []byte("name")...)
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				bytes = append(bytes, []byte("url")...)
				bytes = append(bytes, eightZero...)
				return
			},
		},
		{
			name: "OnlySingleEmptyTag",
			externalItem: ExternalItem{
				Tags: []Tag{
					{},
				},
			},
			id: func() (bytes []byte) {
				for range 2 {
					bytes = append(bytes, eightZero...)
				}
				bytes = binary.LittleEndian.AppendUint64(bytes, 1)
				for range 2 {
					bytes = append(bytes, eightZero...)
				}
				return
			},
		},
		{
			name: "OnlySingleNonEmptyTag",
			externalItem: ExternalItem{
				Tags: []Tag{
					{
						Key:   "key",
						Value: "value",
					},
				},
			},
			id: func() (bytes []byte) {
				for range 2 {
					bytes = append(bytes, eightZero...)
				}
				bytes = binary.LittleEndian.AppendUint64(bytes, 1)
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				bytes = append(bytes, []byte("key")...)
				bytes = binary.LittleEndian.AppendUint64(bytes, 5)
				bytes = append(bytes, []byte("value")...)
				return
			},
		},
		{
			name: "OnlySeveralNonEmptyTags",
			externalItem: ExternalItem{
				Tags: []Tag{
					{
						Key:   "k1",
						Value: "v1",
					},
					{
						Key:   "k2",
						Value: "v2",
					},
					{
						Key:   "k3",
						Value: "v3",
					},
				},
			},
			id: func() (bytes []byte) {
				for range 2 {
					bytes = append(bytes, eightZero...)
				}
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				for i := 1; i <= 3; i++ {
					bytes = binary.LittleEndian.AppendUint64(bytes, 2)
					bytes = fmt.Appendf(bytes, "k%d", i)
					bytes = binary.LittleEndian.AppendUint64(bytes, 2)
					bytes = fmt.Appendf(bytes, "v%d", i)
				}
				return
			},
		},
		{
			name: "OnlySeveralUnsortedEmptyTag",
			externalItem: ExternalItem{
				Tags: []Tag{
					{
						Key:   "k3",
						Value: "v3",
					},
					{
						Key:   "k1",
						Value: "v1",
					},
					{
						Key:   "k2",
						Value: "v2",
					},
				},
			},
			id: func() (bytes []byte) {
				for range 2 {
					bytes = append(bytes, eightZero...)
				}
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				for i := 1; i <= 3; i++ {
					bytes = binary.LittleEndian.AppendUint64(bytes, 2)
					bytes = fmt.Appendf(bytes, "k%d", i)
					bytes = binary.LittleEndian.AppendUint64(bytes, 2)
					bytes = fmt.Appendf(bytes, "v%d", i)
				}
				return
			},
		},
		{
			name: "Everything",
			externalItem: ExternalItem{
				Name:     "name",
				ImageURL: "url",
				Tags: []Tag{
					{
						Key:   "k1",
						Value: "v1",
					},
					{
						Key:   "k2",
						Value: "v2",
					},
					{
						Key:   "k3",
						Value: "v3",
					},
				},
			},
			id: func() (bytes []byte) {
				bytes = binary.LittleEndian.AppendUint64(bytes, 4)
				bytes = append(bytes, []byte("name")...)
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				bytes = append(bytes, []byte("url")...)
				bytes = binary.LittleEndian.AppendUint64(bytes, 3)
				for i := 1; i <= 3; i++ {
					bytes = binary.LittleEndian.AppendUint64(bytes, 2)
					bytes = fmt.Appendf(bytes, "k%d", i)
					bytes = binary.LittleEndian.AppendUint64(bytes, 2)
					bytes = fmt.Appendf(bytes, "v%d", i)
				}
				return
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotID := test.externalItem.id()
			var toPrint string
			for _, b := range test.id() {
				toPrint += fmt.Sprintf(`\x%x`, b)
			}
			r.Equal(test.id(), gotID, "ids equality")
		})
	}
}
