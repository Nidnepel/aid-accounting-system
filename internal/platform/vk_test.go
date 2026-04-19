package platform

import (
	"context"
	"errors"
	"testing"

	vkapi "github.com/SevereCloud/vksdk/v2/api"
	"github.com/SevereCloud/vksdk/v2/object"
)

func TestVKTransportSendMessageCallsMessagesSend(t *testing.T) {
	client := vkapi.NewVK("token")
	calledMethod := ""
	var calledParams vkapi.Params
	client.Handler = func(method string, params ...vkapi.Params) (vkapi.Response, error) {
		calledMethod = method
		if len(params) > 0 {
			calledParams = params[0]
		}
		return vkapi.Response{Response: object.RawMessage("1")}, nil
	}

	transport := NewVKTransportFromClient(client, func() int64 { return 999 })

	if err := transport.SendMessage(context.Background(), 321, "test message"); err != nil {
		t.Fatalf("SendMessage() error = %v, want nil", err)
	}
	if calledMethod != "messages.send" {
		t.Fatalf("handler method = %q, want %q", calledMethod, "messages.send")
	}
	if peerID, ok := calledParams["peer_id"].(int64); !ok || peerID != 321 {
		t.Fatalf("peer_id = %#v, want 321", calledParams["peer_id"])
	}
	if message, ok := calledParams["message"].(string); !ok || message != "test message" {
		t.Fatalf("message = %#v, want %q", calledParams["message"], "test message")
	}
	if randomID, ok := calledParams["random_id"].(int64); !ok || randomID != 999 {
		t.Fatalf("random_id = %#v, want 999", calledParams["random_id"])
	}
}

func TestVKTransportSendMessageReturnsWrappedError(t *testing.T) {
	client := vkapi.NewVK("token")
	client.Handler = func(method string, params ...vkapi.Params) (vkapi.Response, error) {
		return vkapi.Response{}, errors.New("vk down")
	}

	transport := NewVKTransportFromClient(client, func() int64 { return 1 })

	if err := transport.SendMessage(context.Background(), 321, "test message"); err == nil {
		t.Fatal("SendMessage() error = nil, want wrapped error")
	}
}
