package Events

import (
	"MythicStone/Interface"
	"context"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

type Module struct {
	logger  Interface.Logger
	channel *gochannel.GoChannel
}

func (m *Module) onStart(ctx context.Context) error {

	return nil
}

func (m *Module) Subscribe(ctx context.Context, topic string) (<-chan *message.Message, error) {
	m.logger.Info("subscribe topic:", topic)
	messages, err := m.channel.Subscribe(ctx, topic)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func (m *Module) Publish(ctx context.Context, topic string, msg string) error {
	err := m.channel.Publish(topic, message.NewMessage(watermill.NewUUID(), []byte(msg)))
	if err != nil {
		m.logger.Errorf("publish message error: %v", err)
		return err
	}
	return nil
}
