package main

import (
	"flag"
	"io"
	"testing"
)

func TestLiveChecksRequireExplicitFlags(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		want    liveChecks
		invalid bool
	}{
		{nil, liveChecks{}, false},
		{[]string{"-smoke"}, liveChecks{smoke: true}, false},
		{[]string{"-test-self"}, liveChecks{testSelf: true}, false},
		{[]string{"-peer", "12345678901234567890"}, liveChecks{peer: "12345678901234567890"}, false},
		{[]string{"-peer", "g123"}, liveChecks{}, true},
		{[]string{"-peer", "0"}, liveChecks{}, true},
		{[]string{"-peer", "-smoke"}, liveChecks{}, true},
	} {
		var checks liveChecks
		fs := flag.NewFlagSet("zalo-login", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		checks.register(fs)
		err := fs.Parse(tc.args)
		if (err != nil) != tc.invalid || checks != tc.want {
			t.Errorf("%v: got %+v, err=%v, want %+v, invalid=%v", tc.args, checks, err, tc.want, tc.invalid)
		}
	}
}
