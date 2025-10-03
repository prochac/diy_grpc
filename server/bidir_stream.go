package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
	"golang.org/x/sync/errgroup"
)

func myBiDirectionStreamHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.Header.Get("Content-Type") != contentType {
		http.Error(w, "Invalid gRPC request format", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Trailer", trailerStatus)
	w.Header().Add("Trailer", trailerMessage)
	w.WriteHeader(http.StatusOK)
	var msgs []string
	errG, _ := errgroup.WithContext(r.Context())
	errG.Go(func() error {
		for {
			msgIn := &mypackagev1.MyBiDirectionStreamRequest{}
			err := readMessage(r.Body, msgIn)
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			msgs = append(msgs, msgIn.Message)
		}
	})
	errG.Go(func() error {
		for {
			msgOut := &mypackagev1.MyBiDirectionStreamResponse{
				Message: "Server message",
			}
			if err := sendMessage(w, msgOut); err != nil {
				return err
			}
			return nil
		}
	})
	if err := errG.Wait(); err != nil {
		log.Printf("Could not decode request: %v", err)
		w.Header().Set(trailerStatus, "2")
		w.Header().Set(trailerMessage, err.Error())
		return
	}
	finalMsgOut := &mypackagev1.MyBiDirectionStreamResponse{
		Message: "Final server message: " + strings.Join(msgs, ", ") + ", End of stream",
	}
	if err := sendMessage(w, finalMsgOut); err != nil {
		w.Header().Set(trailerStatus, "2")
		w.Header().Set(trailerMessage, err.Error())
		return
	}
	w.Header().Set(trailerStatus, "0")
}
