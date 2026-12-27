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
	sum := sha256.Sum256(i.id())
	return sum[:]
}

func (i ExternalItem) id() []byte {
	id := []byte{}

	writeUint64 := func(i uint64) {
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], i)
		id = append(id, buf[:]...)
	}
	writeString := func(s string) {
		writeUint64(uint64(len(s)))
		id = append(id, []byte(s)...)
	}

	writeString(i.Name)
	writeString(i.ImageURL)

	tags := slices.Clone(i.Tags)
	slices.SortFunc(tags, func(t1 Tag, t2 Tag) int {
		return strings.Compare(t1.Key, t2.Key)
	})

	writeUint64(uint64(len(tags)))
	for _, tag := range tags {
		writeString(tag.Key)
		writeString(tag.Value)
	}

	return id
}

type ExternalItemRef struct {
	ID                  int64
	Hash                []byte
	MatchedByExternalID bool
}
