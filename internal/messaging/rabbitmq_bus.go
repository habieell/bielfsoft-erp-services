package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	DefaultExchangeName = "bielsoft.erp.events"
	DefaultDLXName      = "bielsoft.erp.dlx"
	DefaultQueueName    = "bielsoft.erp.notifications"
	DefaultDLQName      = "bielsoft.erp.notifications.dlq"
)

type EventHandler func(ctx context.Context, ev DomainEvent) error

type BusStats struct {
	Transport   string `json:"transport"`
	Connected   bool   `json:"connected"`
	QueueName   string `json:"queue_name"`
	DLQName     string `json:"dlq_name"`
	Published   int64  `json:"published"`
	Processed   int64  `json:"processed"`
	Retried     int64  `json:"retried"`
	DeadLetters int64  `json:"dead_letters"`
}

// ResilientBus publishes domain events to RabbitMQ (with exchange, queue, and DLQ)
// when RABBITMQ_URL is set and reachable, and falls back to an async in-process
// retry worker with dead-letter capture when running locally without a broker.
type ResilientBus struct {
	amqpURL    string
	conn       *amqp.Connection
	ch         *amqp.Channel
	handler    EventHandler
	maxRetries int
	retryDelay time.Duration

	mu          sync.RWMutex
	connected   bool
	localCh     chan DomainEvent
	deadLetters []DomainEvent
	stopOnce    sync.Once
	stopCh      chan struct{}

	published   atomic.Int64
	processed   atomic.Int64
	retried     atomic.Int64
	deadCount   atomic.Int64
}

var (
	defaultBusMu sync.RWMutex
	defaultBus   *ResilientBus
)

func NewResilientBus(amqpURL string, handler EventHandler) *ResilientBus {
	b := &ResilientBus{
		amqpURL:    strings.TrimSpace(amqpURL),
		handler:    handler,
		maxRetries: 3,
		retryDelay: 500 * time.Millisecond,
		localCh:    make(chan DomainEvent, 256),
		stopCh:     make(chan struct{}),
	}

	if b.amqpURL != "" {
		if err := b.connectAMQP(); err != nil {
			log.Printf("[messaging] RabbitMQ unreachable (%v); falling back to async in-process retry worker", err)
		} else {
			go b.consumeAMQP()
		}
	}

	go b.consumeLocal()
	return b
}

func (b *ResilientBus) connectAMQP() error {
	conn, err := amqp.DialConfig(b.amqpURL, amqp.Config{
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
		Dial:      amqp.DefaultDial(3 * time.Second),
	})
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}

	if err := ch.ExchangeDeclare(DefaultExchangeName, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if err := ch.ExchangeDeclare(DefaultDLXName, "direct", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if _, err := ch.QueueDeclare(DefaultDLQName, true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if err := ch.QueueBind(DefaultDLQName, "dlq", DefaultDLXName, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if _, err := ch.QueueDeclare(DefaultQueueName, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    DefaultDLXName,
		"x-dead-letter-routing-key": "dlq",
	}); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if err := ch.QueueBind(DefaultQueueName, "erp.#", DefaultExchangeName, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	b.mu.Lock()
	b.conn = conn
	b.ch = ch
	b.connected = true
	b.mu.Unlock()
	log.Printf("[messaging] RabbitMQ connected: exchange=%s queue=%s dlq=%s", DefaultExchangeName, DefaultQueueName, DefaultDLQName)
	return nil
}

func (b *ResilientBus) Publish(ctx context.Context, ev DomainEvent) error {
	if ev.OccurredAt.IsZero() {
		ev.OccurredAt = time.Now().UTC()
	}
	if ev.RoutingKey == "" {
		ev.RoutingKey = "erp.notification.generic"
	}
	b.published.Add(1)

	b.mu.RLock()
	connected := b.connected
	ch := b.ch
	b.mu.RUnlock()

	if connected && ch != nil {
		body, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		err = ch.PublishWithContext(ctx, DefaultExchangeName, ev.RoutingKey, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    ev.EventID,
			Timestamp:    ev.OccurredAt,
			Body:         body,
		})
		if err == nil {
			return nil
		}
		log.Printf("[messaging] RabbitMQ publish failed (%v), queueing to local retry worker", err)
	}

	select {
	case b.localCh <- ev:
		return nil
	default:
		b.recordDeadLetter(ev)
		return fmt.Errorf("local event buffer full; event %s moved to dead-letter", ev.EventID)
	}
}

func (b *ResilientBus) consumeAMQP() {
	b.mu.RLock()
	ch := b.ch
	b.mu.RUnlock()
	if ch == nil {
		return
	}
	msgs, err := ch.Consume(DefaultQueueName, "bielsoft-erp-worker", false, false, false, false, nil)
	if err != nil {
		log.Printf("[messaging] RabbitMQ consume error: %v", err)
		return
	}

	for {
		select {
		case <-b.stopCh:
			return
		case d, ok := <-msgs:
			if !ok {
				b.mu.Lock()
				b.connected = false
				b.mu.Unlock()
				return
			}
			var ev DomainEvent
			if err := json.Unmarshal(d.Body, &ev); err != nil {
				_ = d.Nack(false, false) // send malformed payload to DLQ
				b.deadCount.Add(1)
				continue
			}
			if b.executeWithRetry(ev) {
				_ = d.Ack(false)
			} else {
				_ = d.Nack(false, false) // routes to bielsoft.erp.notifications.dlq
			}
		}
	}
}

func (b *ResilientBus) consumeLocal() {
	for {
		select {
		case <-b.stopCh:
			return
		case ev := <-b.localCh:
			b.executeWithRetry(ev)
		}
	}
}

func (b *ResilientBus) executeWithRetry(ev DomainEvent) bool {
	if b.handler == nil {
		b.processed.Add(1)
		return true
	}
	var lastErr error
	for attempt := 1; attempt <= b.maxRetries; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		lastErr = b.handler(ctx, ev)
		cancel()
		if lastErr == nil {
			b.processed.Add(1)
			return true
		}
		if attempt < b.maxRetries {
			b.retried.Add(1)
			time.Sleep(time.Duration(attempt) * b.retryDelay)
		}
	}
	log.Printf("[messaging] event %s (%s) exhausted %d retries (%v) -> dead-letter", ev.EventID, ev.RoutingKey, b.maxRetries, lastErr)
	b.recordDeadLetter(ev)
	return false
}

func (b *ResilientBus) recordDeadLetter(ev DomainEvent) {
	b.deadCount.Add(1)
	b.mu.Lock()
	b.deadLetters = append(b.deadLetters, ev)
	b.mu.Unlock()
}

func (b *ResilientBus) DeadLetters() []DomainEvent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]DomainEvent, len(b.deadLetters))
	copy(out, b.deadLetters)
	return out
}

func (b *ResilientBus) Stats() BusStats {
	b.mu.RLock()
	connected := b.connected
	b.mu.RUnlock()
	transport := "in_memory_retry_fallback"
	if connected {
		transport = "rabbitmq_amqp"
	}
	return BusStats{
		Transport:   transport,
		Connected:   connected,
		QueueName:   DefaultQueueName,
		DLQName:     DefaultDLQName,
		Published:   b.published.Load(),
		Processed:   b.processed.Load(),
		Retried:     b.retried.Load(),
		DeadLetters: b.deadCount.Load(),
	}
}

func (b *ResilientBus) Close() {
	b.stopOnce.Do(func() {
		close(b.stopCh)
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.ch != nil {
			_ = b.ch.Close()
		}
		if b.conn != nil {
			_ = b.conn.Close()
		}
		b.connected = false
	})
}

func InitDefaultBus() *ResilientBus {
	telegram := NewTelegramNotifierFromEnv()
	handler := func(ctx context.Context, ev DomainEvent) error {
		if telegram.Enabled() {
			msg := fmt.Sprintf("<b>[Bielsoft ERP]</b> %s\nID: <code>%s</code>", ev.RoutingKey, ev.EventID)
			if summary, ok := ev.Payload["summary"].(string); ok && summary != "" {
				msg += "\n" + summary
			}
			return telegram.SendAlert(ctx, msg)
		}
		return nil
	}

	bus := NewResilientBus(os.Getenv("RABBITMQ_URL"), handler)
	defaultBusMu.Lock()
	defaultBus = bus
	defaultBusMu.Unlock()
	return bus
}

func GetDefaultBus() *ResilientBus {
	defaultBusMu.RLock()
	b := defaultBus
	defaultBusMu.RUnlock()
	if b != nil {
		return b
	}
	return InitDefaultBus()
}
