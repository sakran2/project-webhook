// Package line provides LINE Messaging API client functionality.
package line

import (
	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
)

// Client wraps the LINE Messaging API client.
type Client struct {
	Bot    *messaging_api.MessagingApiAPI
	Blob   *messaging_api.MessagingApiBlobAPI
	Secret string
}

// NewClient creates a new LINE Messaging API client.
func NewClient(channelToken, channelSecret string) (*Client, error) {
	bot, err := messaging_api.NewMessagingApiAPI(channelToken)
	if err != nil {
		return nil, err
	}

	blob, err := messaging_api.NewMessagingApiBlobAPI(channelToken)
	if err != nil {
		return nil, err
	}

	return &Client{
		Bot:    bot,
		Blob:   blob,
		Secret: channelSecret,
	}, nil
}
