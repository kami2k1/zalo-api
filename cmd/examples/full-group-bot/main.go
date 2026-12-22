// Command full-group-bot responds only to new messages in one configured group.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	zalo "github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

func main() {
	session := flag.String("session", "session.json", "session file")
	target := flag.String("group", "", "required group ID, with or without g")
	flag.Parse()
	id := model.ID(strings.TrimSpace(*target)).WithGroupPrefix()
	if n, err := id.Uint64(); err != nil || n == 0 {
		log.Fatal("supply a valid -group ID")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, *session, id); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func shouldRespond(id model.ID, m event.GroupMessage) bool {
	return !m.IsSelf && !id.IsEmpty() && m.GroupID.WithGroupPrefix() == id
}

func run(ctx context.Context, path string, id model.ID) error {
	c, err := zalo.NewClient(zalo.Config{SessionFile: path, HandlerWorkers: 4, SkipOldMessages: true})
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Auth.LoginQR(ctx, zalo.LoginQROptions{PrintTerminal: true}); err != nil {
		return err
	}
	c.Handle.OnError(func(_ context.Context, err error) { log.Print(err) })
	c.Handle.OnGroupMessage(func(ctx context.Context, m event.GroupMessage) {
		if !shouldRespond(id, m) {
			return
		}
		ctx, stop := context.WithTimeout(ctx, 10*time.Second)
		defer stop()
		if err := respond(ctx, c, m); err != nil {
			log.Print(err)
		}
	})
	c.Handle.OnPollUpdate(func(_ context.Context, p event.PollUpdate) {
		if p.GroupID.WithGroupPrefix() == id {
			log.Printf("poll %d %s", p.PollID, p.Action)
		}
	})
	c.Handle.OnGroupControl(func(_ context.Context, g event.GroupControl) {
		if g.GroupID.WithGroupPrefix() == id {
			log.Printf("group %s", g.SubType)
		}
	})
	return c.Listen(ctx)
}

func respond(ctx context.Context, c *zalo.Client, m event.GroupMessage) error {
	var text string
	switch strings.TrimSpace(m.Content) {
	case "!ping":
		text = "pong!"
	case "!id":
		text = m.GroupID.String()
	case "!help":
		text = "!ping · !id · !info · !heart"
	case "!info":
		info, err := c.Group.GetInfo(ctx, m.GroupID)
		if err != nil {
			return err
		}
		text = fmt.Sprintf("%s · %d thành viên", info.Name, info.TotalMember)
	case "!heart":
		_, err := c.Group.React(ctx, zalo.GroupReactReq{GroupID: m.GroupID, MsgID: m.MsgID, CliMsgID: m.CliMsgID, Icon: model.ReactHeart})
		return err
	default:
		return nil
	}
	_, err := c.Group.SendText(ctx, zalo.GroupTextReq{GroupID: m.GroupID, Text: text})
	return err
}
