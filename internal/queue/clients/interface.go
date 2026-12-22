package clients

import (
	"context"

	"github.com/Fufuhu/go-clamav/config"
)

type ClientInterface interface {
	Poll(ctx context.Context, process func(QueueMessageInterface, config.Configuration, context.Context) error) error
	SendMessage(ctx context.Context, message string) (*string, error)
	ReceiveMessages(ctx context.Context) ([]QueueMessageInterface, error)
	DeleteMessage(ctx context.Context, receiptHandle string) error
}
