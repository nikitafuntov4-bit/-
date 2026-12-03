package broker

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Event — событие для очереди (JSON).
type Event struct {
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
}

// Broker — надстройка над RabbitMQ (fanout exchange "bookinghub")
// с in-memory fallback: если RABBIT_URL недоступен, события идут
// через локальный канал — демо у преподавателя не падает.
type Broker struct {
	mu    sync.RWMutex
	subs  []chan Event
	useMQ bool

	conn *amqp.Connection
	mqch *amqp.Channel
}

const exchange = "bookinghub"

func New(rabbitURL string) *Broker {
	b := &Broker{}
	// Пробуем настоящий RabbitMQ. Dial блокирующий — крутим в горутине с таймаутом
	// через канал, чтобы без брокера старт был быстрым.
	if rabbitURL != "" {
		type res struct {
			conn *amqp.Connection
			err  error
		}
		done := make(chan res, 1)
		go func() {
			c, err := amqp.Dial(rabbitURL)
			done <- res{c, err}
		}()
		select {
		case r := <-done:
			if r.err == nil {
				if ch, err := r.conn.Channel(); err == nil {
					if err := ch.ExchangeDeclare(exchange, "fanout", true, false, false, false, nil); err == nil {
						b.conn = r.conn
						b.mqch = ch
						b.useMQ = true
						go b.consumeLoop()
					}
				}
			}
		case <-time.After(2 * time.Second):
			// брокера нет рядом — остаёмся в memory-режиме
		}
	}
	return b
}

func (b *Broker) consumeLoop() {
	q, err := b.mqch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		return
	}
	if err := b.mqch.QueueBind(q.Name, "", exchange, false, nil); err != nil {
		return
	}
	msgs, err := b.mqch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		return
	}
	for m := range msgs {
		var ev Event
		if err := json.Unmarshal(m.Body, &ev); err == nil {
			b.fanout(ev)
		}
	}
}

// Publish — в RabbitMQ (если подключен) + всегда локальным подписчикам.
func (b *Broker) Publish(ev Event) {
	ev.CreatedAt = time.Now()
	if b.useMQ {
		if body, err := json.Marshal(ev); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = b.mqch.PublishWithContext(ctx, exchange, "", false, false,
				amqp.Publishing{ContentType: "application/json", Body: body})
			cancel()
		}
	}
	b.fanout(ev)
}

func (b *Broker) fanout(ev Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subs {
		select {
		case ch <- ev:
		default: // не блокируем publisher, если consumer занят
		}
	}
}

// Subscribe возвращает канал событий. Consumer: Человек C (Захар).
func (b *Broker) Subscribe(buf int) <-chan Event {
	ch := make(chan Event, buf)
	b.mu.Lock()
	b.subs = append(b.subs, ch)
	b.mu.Unlock()
	return ch
}

func (b *Broker) Close() {
	if b.mqch != nil {
		b.mqch.Close()
	}
	if b.conn != nil {
		b.conn.Close()
	}
}

func (b *Broker) Mode() string {
	if b.useMQ {
		return "rabbitmq"
	}
	return "memory (демо-режим, в docker-compose — rabbitmq)"
}
