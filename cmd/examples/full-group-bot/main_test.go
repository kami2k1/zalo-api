package main

import (
	"testing"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

func TestGroupScope(t *testing.T) {
	for _, tc := range []struct {
		group      model.ID
		self, want bool
	}{
		{"g123", false, true},
		{"123", false, true},
		{"g123", true, false},
		{"g1234", false, false},
		{"", false, false},
	} {
		m := event.GroupMessage{GroupID: tc.group, IsSelf: tc.self}
		if got := shouldRespond("g123", m); got != tc.want {
			t.Errorf("group=%q self=%v: got %v, want %v", tc.group, tc.self, got, tc.want)
		}
	}
}
