package beanstalk

import (
	"context"
	"github.com/beanstalkd/go-beanstalk"
	"time"
)

type Client struct {
	tube *beanstalk.Tube
}

func NewSyncProducer(addr string, tubeName string) (*Client, error) {
	conn, err := beanstalk.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}

	tube := &beanstalk.Tube{
		Conn: conn,
		Name: tubeName,
	}

	return &Client{tube: tube}, nil
}

func (c *Client) Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error) {
	id, err := c.tube.Put(body, priority, delay, ttr)
	if err != nil {
		return 0, err
	}

	return id, nil
}
