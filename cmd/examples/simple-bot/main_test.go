package main

import (
	"flag"
	"strings"
	"testing"

	"github.com/kami2k1/zalo-api/event"
)

func TestBotOptInsAreIndependent(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want botOptions
	}{
		{nil, botOptions{}},
		{[]string{"-allow-calls"}, botOptions{allowCalls: true}},
		{[]string{"-auto-answer"}, botOptions{autoAnswer: true}},
		{[]string{"-auto-friend"}, botOptions{autoFriend: true}},
	} {
		var opts botOptions
		fs := flag.NewFlagSet("simple-bot", flag.ContinueOnError)
		opts.register(fs)
		if err := fs.Parse(tc.args); err != nil {
			t.Fatal(err)
		}
		if opts != tc.want {
			t.Errorf("%v: got %+v, want %+v", tc.args, opts, tc.want)
		}
		for _, cmd := range []string{"!call", "!videocall", "!videocall2"} {
			if strings.Contains(opts.commands(), cmd) != tc.want.allowCalls {
				t.Errorf("%v: wrong help for %s", tc.args, cmd)
			}
		}
		if opts.acceptFriend(event.FriendControl{Action: "req", UID: "123"}) != tc.want.autoFriend ||
			opts.acceptFriend(event.FriendControl{Action: "accept", UID: "123"}) ||
			opts.acceptFriend(event.FriendControl{Action: "req"}) {
			t.Errorf("%v: wrong friend request handling", tc.args)
		}
	}
}
