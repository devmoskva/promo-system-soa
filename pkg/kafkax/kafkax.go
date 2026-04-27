





package kafkax

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)



type Producer interface {
	Publish(ctx context.Context, topic, key string, value any) error
	Close() error
}




type Consumer interface {
	Run(ctx context.Context, handler func(ctx context.Context, key string, value []byte) error) error
	Close() error
}



type ProducerConfig struct {
	Brokers      []string
	WriteTimeout time.Duration
}




type kafkaProducer struct {
	cfg     ProducerConfig
	mu      sync.Mutex
	writers map[string]*kafka.Writer
}

func NewProducer(cfg ProducerConfig) Producer {
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 10 * time.Second
	}
	return &kafkaProducer{cfg: cfg, writers: make(map[string]*kafka.Writer)}
}

func (p *kafkaProducer) writerFor(topic string) *kafka.Writer {
	p.mu.Lock()
	defer p.mu.Unlock()
	if w, ok := p.writers[topic]; ok {
		return w
	}
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers:      p.cfg.Brokers,
		Topic:        topic,
		Balancer:     &kafka.Hash{}, 
		WriteTimeout: p.cfg.WriteTimeout,
	})
	p.writers[topic] = w
	return w
}

func (p *kafkaProducer) Publish(ctx context.Context, topic, key string, value any) error {
	if topic == "" {
		return errors.New("kafkax: topic is required")
	}
	body, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("kafkax: marshal: %w", err)
	}
	return p.writerFor(topic).WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: body,
		Time:  time.Now(),
	})
}

func (p *kafkaProducer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var firstErr error
	for _, w := range p.writers {
		if err := w.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	p.writers = nil
	return firstErr
}



type ConsumerConfig struct {
	Brokers []string
	GroupID string
	Topic   string
}

type kafkaConsumer struct {
	reader *kafka.Reader
}

func NewConsumer(cfg ConsumerConfig) Consumer {
	return &kafkaConsumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  cfg.Brokers,
			GroupID:  cfg.GroupID,
			Topic:    cfg.Topic,
			MinBytes: 1,
			MaxBytes: 10e6,
		}),
	}
}

func (c *kafkaConsumer) Run(ctx context.Context, handler func(ctx context.Context, key string, value []byte) error) error {
	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("kafkax: fetch: %w", err)
		}
		if err := handler(ctx, string(m.Key), m.Value); err != nil {
			
			
			
			return fmt.Errorf("kafkax: handle: %w", err)
		}
		if err := c.reader.CommitMessages(ctx, m); err != nil {
			return fmt.Errorf("kafkax: commit: %w", err)
		}
	}
}

func (c *kafkaConsumer) Close() error { return c.reader.Close() }
