package main

import (
	"context"
	"iter"
	"net/http"

	"google.golang.org/protobuf/proto"
)

type (
	UnaryHandlerFunc[REQ, RES proto.Message]             func(ctx context.Context, req REQ) (RES, error)
	ClientStreamHandlerFunc[REQ, RES proto.Message]      func(ctx context.Context, reqs iter.Seq2[REQ, error]) (RES, error)
	ServerStreamHandlerFunc[REQ, RES proto.Message]      func(ctx context.Context, req REQ) (iter.Seq2[RES, error], error)
	BiDirectionStreamHandlerFunc[REQ, RES proto.Message] func(ctx context.Context, reqs iter.Seq2[REQ, error]) (iter.Seq2[RES, error], error)
)

type protoRequest[T any] interface {
	*T
	proto.Message
}

func RegisterUnary[T any, REQ protoRequest[T], RES proto.Message](r *http.ServeMux, pattern string, handler UnaryHandlerFunc[REQ, RES]) {
	r.Handle(http.MethodPost+" "+pattern, myUnaryHandler(handler))
}

func RegisterServerStream[T any, REQ protoRequest[T], RES proto.Message](r *http.ServeMux, pattern string, handler ServerStreamHandlerFunc[REQ, RES]) {
	r.Handle(http.MethodPost+" "+pattern, myServerStreamHandler(handler))
}

func RegisterClientStream[T any, REQ protoRequest[T], RES proto.Message](r *http.ServeMux, pattern string, handler ClientStreamHandlerFunc[REQ, RES]) {
	r.Handle(http.MethodPost+" "+pattern, myClientStreamHandler(handler))
}

func RegisterBiDirectionStream[T any, REQ protoRequest[T], RES proto.Message](r *http.ServeMux, pattern string, handler BiDirectionStreamHandlerFunc[REQ, RES]) {
	r.Handle(http.MethodPost+" "+pattern, myBiDirectionStreamHandler(handler))
}

func BuildRoute(package_, service, method string) string {
	if package_ == "" {
		return "/" + service + "/" + method
	}
	return "/" + package_ + "." + service + "/" + method
}

type ServiceRoute struct {
	package_, service string
}

func NewServiceRoute(package_, service string) *ServiceRoute {
	return &ServiceRoute{
		package_: package_,
		service:  service,
	}
}

func (rb *ServiceRoute) Method(method string) string {
	return BuildRoute(rb.package_, rb.service, method)
}
