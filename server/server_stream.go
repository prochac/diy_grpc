package main

import (
	"context"
	"errors"
	"iter"
	"log"
	"net/http"
	"strconv"

	"google.golang.org/protobuf/proto"
)

func myServerStreamHandler[T any, REQ protoRequest[T], RES proto.Message](
	fn func(ctx context.Context, req REQ) (iter.Seq2[RES, error], error),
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
		req := REQ(new(T))
		if err := readMessage(r.Body, req); err != nil {
			log.Printf("Could not decode request: %v", err)
			w.Header().Set(trailerStatus, "2")
			w.Header().Set(trailerMessage, "Failed to decode request")
			return
		}
		resp, err := fn(r.Context(), req)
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
