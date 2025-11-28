package beanstalk

import (
	"errors"
	"fmt"
	"log"
	"time"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"github.com/beanstalkd/go-beanstalk"
)

type Consumer struct {
	tubeSet *beanstalk.TubeSet
	conn    *beanstalk.Conn
}

func NewConsumer(addr string, tubeName string) *Consumer {
	conn, err := beanstalk.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("Error connecting to beanstalk: %v", err)
	}
	tubeSet := beanstalk.NewTubeSet(conn, tubeName)
	return &Consumer{tubeSet: tubeSet, conn: conn}
}

func (c *Consumer) GetJob(timeoutSeconds int) ([]byte, error) {
	id, body, err := c.tubeSet.Reserve(time.Duration(timeoutSeconds) * time.Second)
	if err != nil {
		if errors.Is(err, beanstalk.ErrTimeout) {
			return nil, service.ErrorTimeout
		}
		return nil, fmt.Errorf("error reserving job: %v", err)
	}
	err = c.conn.Delete(id)
	if err != nil {
		return nil, fmt.Errorf("error deleting job: %v", err)
	}
	return body, nil
}
