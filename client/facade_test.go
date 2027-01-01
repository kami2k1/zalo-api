package client_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/client"
	"github.com/kami2k1/zalo-api/event"
)

// Compile against the old import without an explicit package alias. Callers
// must be able to exchange values and callbacks with the implementation.
var (
	_ func(client.Config) (*client.Client, error)                         = zalo.NewClient
	_ func(zalo.Config) (*zalo.Client, error)                             = client.NewClient
	_ func(*zalo.Dispatcher, func(context.Context, event.Message)) func() = (*client.Dispatcher).OnMessage
	_ *client.MessageService                                              = (*zalo.MessageService)(nil)
	_ *zalo.APIError                                                      = (*client.APIError)(nil)
)

func TestRootImportCompatibility(t *testing.T) {
	c, err := zalo.NewClient(zalo.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var impl *client.Client = c
	if impl.Message == nil || c.Message != impl.Message || c.Handle != impl.Handle {
		t.Fatal("services do not share the client")
	}
	q := zalo.FormatQueueKey(611, 42)
	if cmd, sub, ok := client.ParseQueueKey(q); !ok || cmd != 611 || sub != 42 {
		t.Fatal("queue key wrapper lost arguments")
	}
	err = fmt.Errorf("wrapped: %w", &client.APIError{ErrorCode: zalo.CodeSessionExpired})
	var apiErr *zalo.APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, zalo.ErrSessionExpired) || zalo.ErrSessionExpired != client.ErrSessionExpired {
		t.Fatal("sentinel or concrete error identity changed")
	}
}
