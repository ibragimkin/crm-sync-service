package beanstalk

import (
	"context"
	"log"
	"time"

	"github.com/beanstalkd/go-beanstalk"
)

type Producer struct {
	tube *beanstalk.Tube
}

func NewSyncProducer(addr string, tubeName string) *Producer {
	conn, err := beanstalk.Dial("tcp", addr)
	if err != nil {
		log.Fatal("error connecting to beanstalk: ", err)
		return nil
	}

	tube := &beanstalk.Tube{
		Conn: conn,
		Name: tubeName,
	}

	return &Producer{tube: tube}
}

func (c *Producer) Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error) {
	id, err := c.tube.Put(body, priority, delay, ttr)
	if err != nil {
		return 0, err
	}

	return id, nil
}
