package platform

import (
	"context"
	"errors"
	"fmt"
	"time"

	vkapi "github.com/SevereCloud/vksdk/v2/api"
)

type VKTransport struct {
	client   *vkapi.VK
	randomID func() int64
}

func NewVKTransport(apiToken string) *VKTransport {
	return NewVKTransportFromClient(vkapi.NewVK(apiToken), func() int64 {
		return time.Now().UnixNano()
	})
}

func NewVKTransportFromClient(client *vkapi.VK, randomID func() int64) *VKTransport {
	if randomID == nil {
		randomID = func() int64 {
			return time.Now().UnixNano()
		}
	}

	return &VKTransport{
		client:   client,
		randomID: randomID,
	}
}

func (t *VKTransport) SendMessage(ctx context.Context, peerID int64, message string) error {
	if t == nil || t.client == nil {
		return errors.New("vk client is not configured")
	}
	if peerID <= 0 {
		return errors.New("vk peer id must be positive")
	}
	if message == "" {
		return errors.New("vk message must not be empty")
	}

	_, err := t.client.MessagesSend(vkapi.Params{
		"peer_id":   peerID,
		"message":   message,
		"random_id": t.randomID(),
	}.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("vk messages.send: %w", err)
	}

	return nil
}
