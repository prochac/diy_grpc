package main

import (
	"log"
	"net/http"

	"google.golang.org/grpc/examples/data"
)

func main() {
	mux := http.NewServeMux()

	var svc Service
	RegisterUnary(mux, svc.Route().Method("MyUnary"), svc.MyUnary)
	RegisterClientStream(mux, svc.Route().Method("MyClientStream"), svc.MyClientStream)
	RegisterServerStream(mux, svc.Route().Method("MyServerStream"), svc.MyServerStream)
	RegisterBiDirectionStream(mux, svc.Route().Method("MyBiDirectionStream"), svc.MyBiDirectionStream)

	log.Printf("Starting gRPC-like server on https://%s...", gRPCHost)
	log.Fatal(http.ListenAndServeTLS(gRPCHost,
		data.Path("x509/server_cert.pem"),
		data.Path("x509/server_key.pem"),
		mux,
	))
}
