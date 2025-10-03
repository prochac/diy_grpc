package main

import (
	"fmt"
	"log"
	"net/http"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
)

func myServerStreamHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.Header.Get("Content-Type") != contentType {
		http.Error(w, "Invalid gRPC request format", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Trailer", trailerStatus)
	w.Header().Add("Trailer", trailerMessage)
	w.WriteHeader(http.StatusOK)
	req := &mypackagev1.MyServerStreamRequest{}
	if err := readMessage(r.Body, req); err != nil {
		log.Printf("Could not decode request: %v", err)
		w.Header().Set(trailerStatus, "2")
		w.Header().Set(trailerMessage, "Failed to decode request")
		return
	}
	reqName := "ClientName"
	msg1 := &mypackagev1.MyServerStreamResponse{
		Message: fmt.Sprintf("Welcome, %s! Sending data...", reqName),
	}
	if err := sendMessage(w, msg1); err != nil {
		log.Printf("Failed to send first message: %v", err)
		w.Header().Set(trailerStatus, "2")
		w.Header().Set(trailerMessage, err.Error())
		return
	}
	msg2 := &mypackagev1.MyServerStreamResponse{
		Message: fmt.Sprintf("Welcome, %s! Sending data...", reqName),
	}
	if err := sendMessage(w, msg2); err != nil {
		log.Printf("Failed to send second message: %v", err)
		w.Header().Set(trailerStatus, "2")
		w.Header().Set(trailerMessage, err.Error())
		return
	}
	w.Header().Set(trailerStatus, "0")
}
