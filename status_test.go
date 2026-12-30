package whatsmeow

import (
	"testing"

	"go.mau.fi/whatsmeow/store"
)

// A node type without a handler is dropped without an acknowledgement, which blocks
// everything the server has queued behind it.
func TestStatusNodesHaveHandler(t *testing.T) {
	cli := NewClient(&store.Device{}, nil)
	if cli.nodeHandlers["status"] == nil {
		t.Fatal("<status> nodes have no handler, so they are never acknowledged")
	}
}
