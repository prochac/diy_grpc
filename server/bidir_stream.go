package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"log"
	"net/http"
	"strconv"

	"google.golang.org/protobuf/proto"
)

func myBiDirectionStreamHandler[T any, REQ protoRequest[T], RES proto.Message](
	fn func(ctx context.Context, reqs iter.Seq2[REQ, error]) (iter.Seq2[RES, error], error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != contentType {
			http.Error(w, "Invalid gRPC request format", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Trailer", trailerStatus)
		w.Header().Add("Trailer", trailerMessage)
		w.WriteHeader(http.StatusOK)
		reqs := iter.Seq2[REQ, error](func(yield func(REQ, error) bool) {
			for {
				req := REQ(new(T))
				err := readMessage(r.Body, req)
				if errors.Is(err, io.EOF) {
					return
				}
				if err != nil {
					if !yield(req, fmt.Errorf("decoding request: %w", err)) {
						return
					}
				}
				if !yield(req, nil) {
					return
				}
			}
		})
		resp, err := fn(r.Context(), reqs)
		if err != nil {
			respStatus := "2"
			var gs grpcStatus
			if errors.As(err, &gs) {
				respStatus = strconv.FormatInt(int64(gs.GRPCStatus()), 10)
			}
			w.Header().Set(trailerStatus, respStatus)
			w.Header().Set(trailerMessage, err.Error())
			return
		}
		for res, err := range resp {
			if err != nil {
				respStatus := "2"
				var gs grpcStatus
				if errors.As(err, &gs) {
					respStatus = strconv.FormatInt(int64(gs.GRPCStatus()), 10)
				}
				w.Header().Set(trailerStatus, respStatus)
				w.Header().Set(trailerMessage, err.Error())
				return
			}

			if err := sendMessage(w, res); err != nil {
				log.Printf("Failed to send first message: %v", err)
				w.Header().Set(trailerStatus, "2")
				w.Header().Set(trailerMessage, err.Error())
				return
			}
		}
		w.Header().Set(trailerStatus, "0")
	}
}
