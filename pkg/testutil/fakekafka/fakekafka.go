










package fakekafka

import (
	"context"
	"encoding/json"
	"sync"
)


type Message struct {
	Topic string
	Key   string
	Value []byte
}



type Broker struct {
	mu          sync.Mutex
	subscribers map[string][]chan Message 
	history     map[string][]Message       
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[string][]chan Message),
		history:     make(map[string][]Message),
	}
}




func (b *Broker) Publish(topic, key string, value []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	msg := Message{Topic: topic, Key: key, Value: value}
	b.history[topic] = append(b.history[topic], msg)
	for _, ch := range b.subscribers[topic] {
		
		
		
		ch <- msg
	}
}





func (b *Broker) Subscribe(topic string, buffer int) <-chan Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	if buffer <= 0 {
		buffer = 64
	}
	ch := make(chan Message, buffer)
	for _, m := range b.history[topic] {
		ch <- m
	}
	b.subscribers[topic] = append(b.subscribers[topic], ch)
	return ch
}



func (b *Broker) History(topic string) []Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Message, len(b.history[topic]))
	copy(out, b.history[topic])
	return out
}



type producer struct {
	broker *Broker
}

func NewProducer(b *Broker) *producer { return &producer{broker: b} }

func (p *producer) Publish(_ context.Context, topic, key string, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	p.broker.Publish(topic, key, body)
	return nil
}

func (p *producer) Close() error { return nil }



type consumer struct {
	broker *Broker
	topic  string
}

func NewConsumer(b *Broker, topic string) *consumer {
	return &consumer{broker: b, topic: topic}
}




func (c *consumer) Run(ctx context.Context, handler func(ctx context.Context, key string, value []byte) error) error {
	ch := c.broker.Subscribe(c.topic, 64)
	for {
		select {
		case <-ctx.Done():
			return nil
		case m := <-ch:
			if err := handler(ctx, m.Key, m.Value); err != nil {
				return err
			}
		}
	}
}

func (c *consumer) Close() error { return nil }
