package item

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"strings"
)

type ExternalItem struct {
	ID       string
	Name     string
	ImageURL string
	Tags     []Tag
}

func (i ExternalItem) Hash() []byte {
	hash := sha256.New()

	writeUint64 := func(i uint64) {
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], i)
	}
	writeString := func(s string) {
		writeUint64(uint64(len(s)))
		hash.Write([]byte(s))
	}

	writeString(i.Name)
	writeString(i.ImageURL)

	tags := slices.Clone(i.Tags)
	slices.SortFunc(tags, func(t1 Tag, t2 Tag) int {
		return strings.Compare(t1.Key, t2.Key)
	})
	for i, tag := range tags {
		values := slices.Clone(tag.Values)
		slices.Sort(values)
		tags[i].Values = values
	}

	writeUint64(uint64(len(tags)))
	for _, tag := range tags {
		writeString(tag.Key)
		writeUint64(uint64(len(tag.Values)))
		for _, value := range tag.Values {
			writeString(value)
		}
	}

	return hash.Sum(nil)
}
