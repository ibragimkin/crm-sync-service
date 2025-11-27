package beanstalk

import (
	"context"
	"fmt"
	"log"
	"time"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"github.com/beanstalkd/go-beanstalk"
)

type Client struct {
	tube *beanstalk.Tube
}

func NewSyncProducer(addr string, tubeName string) *Client {
	conn, err := beanstalk.Dial("tcp", addr)
	if err != nil {
		log.Fatal("error connecting to beanstalk: ", err)
		return nil
	}

	tube := &beanstalk.Tube{
		Conn: conn,
		Name: tubeName,
	}

	return &Client{tube: tube}
}

func (c *Client) Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error) {
	id, err := c.tube.Put(body, priority, delay, ttr)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (c *Client) Get(ctx context.Context) (*domain.Contact, error) {
	for {
		beanstalk.Tube{}
		c.tube.
		_, body, err := c
		if err != nil {
			continue
		}
		fmt.Println("Got job:")
		fmt.Println(string(body))
	}
}
