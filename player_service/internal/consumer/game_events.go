package consumer

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
	"vzorvi/player_service/internal/models"
)

type Processor interface {
	Apply(context.Context, models.Notice) error
}

func Consume(ctx context.Context, addr string, p Processor) {
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{addr}, GroupID: "player-stats-v1", GroupTopics: []string{models.Completed, models.Death, models.Monster}, MaxWait: 250 * time.Millisecond})
	defer reader.Close()
	for ctx.Err() == nil {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}
		var e models.Notice
		if json.Unmarshal(msg.Value, &e) != nil || e.Topic != msg.Topic || e.ID == "" {
			log.Print("invalid event", msg.Topic)
		} else {
			for ctx.Err() == nil {
				if err = p.Apply(ctx, e); err == nil {
					break
				}
				log.Print(err)
				time.Sleep(time.Second)
			}
		}
		if err = reader.CommitMessages(ctx, msg); err != nil {
			log.Print(err)
		}
	}
}
