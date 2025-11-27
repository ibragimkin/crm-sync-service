package beanstalk

import (
	"log"
	"time"

	"github.com/beanstalkd/go-beanstalk"
)

type Consumer struct {
	tubeSet *beanstalk.TubeSet
}

func NewConsumer(addr string, tubeName string) *Consumer {
	conn, err := beanstalk.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("Error connecting to beanstalk: %v", err)
	}
	tubeSet := beanstalk.NewTubeSet(conn, tubeName)
	return &Consumer{tubeSet: tubeSet}
}

func (consumer *Consumer) Get(timeoutSeconds int) ([]byte, error) {
	_, body, err := consumer.tubeSet.Reserve(time.Duration(timeoutSeconds) * time.Second)
	if err != nil {
		return nil, err
	}
	return body, nil
}
