package ws

import (
	"net/http"

	"github.com/coder/websocket"
)

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	client := NewClient(c)
	h.Register(client)
	defer h.Unregister(client)
	for {
		if _, _, err := c.Read(r.Context()); err != nil {
			return
		}
	}
}
