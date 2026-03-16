package main

import (
	"context"
	"fmt"
	"log"

	pb "mygrpc/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to server
	// conn, err := grpc.Dial("localhost:50051",
	// 	grpc.WithTransportCredentials(insecure.NewCredentials()))
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer conn.Close()

	// client := pb.NewGreeterClient(conn)

	// // Call RPC
	// resp, err := client.SayHello(context.Background(),
	// 	&pb.HelloRequest{Name: "Bạn"})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("Response:", resp.Message)

	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewGreeterClient(conn)

	resp, err := client.SayHello(context.Background(),
		&pb.HelloRequest{Name: "Bạn"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Response:", resp.Message)
}
