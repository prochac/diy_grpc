package main

import (
	"context"
	"crypto/tls"
	"errors"
	"io"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	conn, err := grpc.NewClient("localhost:8443",
		// grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
			InsecureSkipVerify: true,
		})),
	)

	if err != nil {
		panic(err)
	}
	c := mypackagev1.NewMyServiceClient(conn)
	{
		resp, err := c.MyUnary(context.Background(), &mypackagev1.MyUnaryRequest{
			Message: "Hello from gRPC client",
		})
		if err != nil {
			panic(err)
		}
		println("unary", resp.Message)
	}
	{
		str, err := c.MyServerStream(context.Background(), &mypackagev1.MyServerStreamRequest{
			Message: "Hello from gRPC client",
		})
		if err != nil {
			panic(err)
		}
		for {
			resp, err := str.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				panic(err)
			}
			println("sever-stream", resp.Message)
		}
	}
	{
		str, err := c.MyClientStream(context.Background())
		if err != nil {
			panic(err)
		}
		if err := str.Send(&mypackagev1.MyClientStreamRequest{Message: "msg1"}); err != nil {
			panic(err)
		}
		if err := str.Send(&mypackagev1.MyClientStreamRequest{Message: "msg2"}); err != nil {
			panic(err)
		}
		resp, err := str.CloseAndRecv()
		if err != nil {
			panic(err)
		}
		println("client-stream", resp.Message)
	}
	{
		str, err := c.MyBiDirectionStream(context.Background())
		if err != nil {
			panic(err)
		}
		if err := str.Send(&mypackagev1.MyBiDirectionStreamRequest{Message: "msg1"}); err != nil {
			panic(err)
		}
		if err := str.Send(&mypackagev1.MyBiDirectionStreamRequest{Message: "msg2"}); err != nil {
			panic(err)
		}
		errG, _ := errgroup.WithContext(context.Background())
		errG.Go(func() error {
			for {
				resp, err := str.Recv()
				if errors.Is(err, io.EOF) {
					return nil
				}
				if err != nil {
					return err
				}
				println("bidi recv", resp.Message)
			}
		})
		errG.Go(func() error {
			for i := 0; i < 10; i++ {
				if err := str.Send(&mypackagev1.MyBiDirectionStreamRequest{Message: "msg from loop"}); err != nil {
					return err
				}
			}
			return str.CloseSend()
		})
		if err := errG.Wait(); err != nil {
			panic(err)
		}
	}
}
