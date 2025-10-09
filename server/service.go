package main

import (
	"context"
	"fmt"
	"iter"
	"strings"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
)

type Service struct {
}

func (s *Service) Route() *ServiceRoute {
	return NewServiceRoute("mypackage.v1", "MyService")
}

func (s *Service) MyUnary(ctx context.Context, req *mypackagev1.MyUnaryRequest) (*mypackagev1.MyUnaryResponse, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return &mypackagev1.MyUnaryResponse{Message: fmt.Sprintf("Hello, %s!", req.Message)}, nil
}

func (s *Service) MyClientStream(ctx context.Context, reqs iter.Seq2[*mypackagev1.MyClientStreamRequest, error]) (*mypackagev1.MyClientStreamResponse, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var msgs []string
	for req, err := range reqs {
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, req.Message)
	}
	resp := &mypackagev1.MyClientStreamResponse{
		Message: fmt.Sprintf("Received messages: %s, %s", strings.Join(msgs, ", "), "End of stream"),
	}
	return resp, nil
}

func (s *Service) MyServerStream(ctx context.Context, req *mypackagev1.MyServerStreamRequest) (iter.Seq2[*mypackagev1.MyServerStreamResponse, error], error) {
	respMsg := &mypackagev1.MyServerStreamResponse{
		Message: fmt.Sprintf("Welcome, %s! Sending data...", req.Message),
	}
	resp := iter.Seq2[*mypackagev1.MyServerStreamResponse, error](
		func(yield func(*mypackagev1.MyServerStreamResponse, error) bool) {
			for range 2 {
				if ctx.Err() != nil {
					yield(nil, ctx.Err())
					return
				}
				if !yield(respMsg, nil) {
					return
				}
			}
		},
	)
	return resp, nil
}

func (s *Service) MyBiDirectionStream(ctx context.Context, reqs iter.Seq2[*mypackagev1.MyBiDirectionStreamRequest, error]) (iter.Seq2[*mypackagev1.MyBiDirectionStreamResponse, error], error) {
	nextReq, stopReqs := iter.Pull2(reqs)
	resp := iter.Seq2[*mypackagev1.MyBiDirectionStreamResponse, error](
		func(yield func(*mypackagev1.MyBiDirectionStreamResponse, error) bool) {
			defer stopReqs()
			for {
				if ctx.Err() != nil {
					yield(nil, ctx.Err())
					return
				}
				req, err, ok := nextReq()
				if !ok {
					// end of input stream
					return
				}
				if err != nil {
					yield(nil, err)
					return
				}
				resp := &mypackagev1.MyBiDirectionStreamResponse{
					Message: fmt.Sprintf("Echo: %s", req.Message),
				}
				if !yield(resp, nil) {
					return
				}
			}
		},
	)
	return resp, nil
}
