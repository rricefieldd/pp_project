package producer

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
	"vzorvi/game_service/internal/models"
)

type Outbox interface {
	Next(context.Context) ([]byte, error)
	Ack(context.Context, string) error
}
type Writer interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

func Flush(ctx context.Context, queue Outbox, writer Writer) error {
	b, err := queue.Next(ctx)
	if err != nil {
		return err
	}
	var n models.Notice
	if err = json.Unmarshal(b, &n); err != nil {
		return err
	}
	if err = writer.WriteMessages(ctx, kafka.Message{Topic: n.Topic, Key: []byte(n.Session), Value: b}); err != nil {
		return err
	}
	return queue.Ack(ctx, n.ID)
}
func Publish(ctx context.Context, addr string, queue Outbox) {
	writer := &kafka.Writer{Addr: kafka.TCP(addr), RequiredAcks: kafka.RequireAll, BatchSize: 1, AllowAutoTopicCreation: true, Balancer: &kafka.Hash{}}
	defer writer.Close()
	for ctx.Err() == nil {
		err := Flush(ctx, queue, writer)
		if err == sql.ErrNoRows {
			time.Sleep(250 * time.Millisecond)
		} else if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
		}
	}
}
