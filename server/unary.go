package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"google.golang.org/protobuf/proto"
)

type grpcStatus interface {
	GRPCStatus() int32
}

func myUnaryHandler[T any, REQ protoRequest[T], RES proto.Message](
	fn func(ctx context.Context, req REQ) (RES, error),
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
			w.Header().Set(trailerMessage, err.Error())
			return
		}
		var resp RES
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
		if err := sendMessage(w, resp); err != nil {
			log.Printf("Failed to send response: %v", err)
			w.Header().Set(trailerStatus, "2")
			w.Header().Set(trailerMessage, err.Error())
		}
		w.Header().Set(trailerStatus, "0")
	}
}
