package ws

import (
	"context"
	"sync"

	"github.com/coder/websocket"
)

type Client struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func NewClient(conn *websocket.Conn) *Client { return &Client{conn: conn} }

func (c *Client) Send(payload []byte) {
	if c == nil || c.conn == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.Write(contextBackground(), websocket.MessageText, payload)
}

func contextBackground() context.Context { return context.Background() }
