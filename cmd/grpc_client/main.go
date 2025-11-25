package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/grpc/v1/gen"
)

func main() {
	conn, err := grpc.Dial(
		"localhost:8091",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewAccountServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	accountId := "32768718"

	resp, err := client.UnsubscribeAccount(ctx, &pb.UnsubscribeAccountRequest{
		AccountId: accountId,
	})
	if err != nil {
		log.Fatalf("RPC error: %v", err)
	}

	log.Println("UnsubscribeAccount response:")
	log.Printf("Done: %v\n", resp.GetDone())
	log.Printf("Message: %s\n", resp.GetMessage())
}
