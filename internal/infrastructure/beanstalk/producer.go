package beanstalk

import (
	"context"
	"time"
)

func (c *Producer) Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error) {
	id, err := c.tube.Put(body, priority, delay, ttr)
	if err != nil {
		return 0, err
	}

	return id, nil
}
