// Command zalo-cli signs in, reads account data or watches decoded event metadata.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"

	zalo "github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

func main() {
	session := flag.String("session", "session.json", "session file")
	force := flag.Bool("force-qr", false, "start a new QR login")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: zalo-cli [flags] login|me|friends|groups|group ID|labels|banner|listen|logout")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *session, *force, flag.Args()); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run(ctx context.Context, session string, force bool, args []string) error {
	if len(args) == 0 {
		return errors.New("missing command")
	}
	switch args[0] {
	case "group":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return errors.New("group requires an ID")
		}
	case "login", "me", "friends", "groups", "labels", "banner", "listen", "logout":
		if len(args) != 1 {
			return errors.New("unexpected arguments")
		}
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	c, err := zalo.NewClient(zalo.Config{SessionFile: session, Output: os.Stderr, SkipOldMessages: true})
	if err != nil {
		return err
	}
	defer c.Close()
	if args[0] == "logout" {
		if c.Session().DecryptKey == "" {
			return zalo.ErrNotAuthenticated
		}
		return c.Auth.Logout(ctx)
	}
	if err := c.Auth.LoginQR(ctx, zalo.LoginQROptions{PrintTerminal: true, Force: force}); err != nil {
		return err
	}
	if args[0] == "listen" {
		c.Handle.OnRawFrame(func(_ context.Context, f event.RawFrame) {
			fmt.Printf("cmd=%d sub=%d bytes=%d\n", f.Cmd, f.SubCmd, len(f.Payload))
		})
		c.Handle.OnError(func(_ context.Context, err error) { log.Print(err) })
		return c.Listen(ctx)
	}
	var result any
	switch args[0] {
	case "login":
		result = map[string]model.ID{"uid": c.SelfID()}
	case "me":
		result, err = c.Profile.GetMe(ctx)
	case "friends":
		result, err = c.Profile.GetFriends(ctx, 1, 50, 0)
	case "groups":
		result, err = c.Group.ListV4(ctx)
	case "group":
		result, err = c.Group.GetInfo(ctx, model.ID(args[1]))
	case "labels":
		result, err = c.Label.Get(ctx)
	case "banner":
		result, err = c.Setting.GetBannerInfo(ctx)
	}
	if err != nil {
		return err
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	return out.Encode(result)
}
