package beanstalk

import (
	"log"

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
