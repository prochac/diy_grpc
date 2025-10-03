package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
	"google.golang.org/grpc/examples/data"
	"google.golang.org/protobuf/proto"
)

const gRPCHost = "localhost:8443"

// --- gRPC Protocol Constants ---

// The Content-Type header gRPC requires
const contentType = "application/grpc"

// The 5-byte gRPC frame prefix:
// Byte 0: Compression flag (0 = uncompressed)
// Bytes 1-4: Message Length (Big-Endian 32-bit integer)
const frameHeaderLen = 5

// The gRPC protocol status header (sent as an HTTP/2 trailer)
const trailerStatus = "Grpc-Status"
const trailerMessage = "Grpc-Message"

// --- Utility Functions for Protocol Framing ---

func readMessage(r io.Reader, m proto.Message) error {
	// 1. Read the 5-byte gRPC frame header
	header := make([]byte, frameHeaderLen)
	if _, err := io.ReadFull(r, header); err != nil {
		return err
	}
	// 2. Extract the length of the message from bytes 1-4
	length := (uint32(header[1]) << 24) | (uint32(header[2]) << 16) | (uint32(header[3]) << 8) | uint32(header[4])

	// 3. Read the message payload based on the extracted length
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return err
	}
	// 4. Unmarshal the payload into the provided proto.Message
	if err := proto.Unmarshal(payload, m); err != nil {
		return err
	}
	return nil
}

func sendMessage(w io.Writer, msg proto.Message) error {
	payload, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	framedMsg := encodeMessage(payload)
	if _, err := w.Write(framedMsg); err != nil {
		return err
	}
	return nil
}

// encodeMessage prepends the 5-byte gRPC framing header to the payload.
func encodeMessage(payload []byte) []byte {
	// 1. Get length of payload (4 bytes)
	length := uint32(len(payload))

	// 2. Create 5-byte header buffer
	header := make([]byte, frameHeaderLen)

	// Byte 0: Compression flag (0x00 for uncompressed)
	header[0] = 0x00

	// Bytes 1-4: Write length in Big-Endian order
	header[1] = byte(length >> 24)
	header[2] = byte(length >> 16)
	header[3] = byte(length >> 8)
	header[4] = byte(length)

	// 3. Prepend header to payload
	return append(header, payload...)
}

func main() {
	http.HandleFunc(mypackagev1.MyService_MyUnary_FullMethodName, myUnaryHandler(
		func(ctx context.Context, req *mypackagev1.MyUnaryRequest) (*mypackagev1.MyUnaryResponse, error) {
			return &mypackagev1.MyUnaryResponse{Message: "Hello from gRPC-like server"}, nil
		}),
	)
	http.HandleFunc(mypackagev1.MyService_MyServerStream_FullMethodName, myServerStreamHandler)
	http.HandleFunc(mypackagev1.MyService_MyClientStream_FullMethodName, myClientStreamHandler(
		// TODO seq.Iter for requests
		func(ctx context.Context, reqs []*mypackagev1.MyClientStreamRequest) (*mypackagev1.MyClientStreamResponse, error) {
			var msgs []string
			for _, req := range reqs {
				msgs = append(msgs, req.Message)
			}
			resp := &mypackagev1.MyClientStreamResponse{
				Message: fmt.Sprintf("Received messages: %s, %s", strings.Join(msgs, ", "), "End of stream"),
			}
			return resp, nil
		},
	))
	http.HandleFunc(mypackagev1.MyService_MyBiDirectionStream_FullMethodName, myBiDirectionStreamHandler)

	log.Printf("Starting gRPC-like server on https://%s...", gRPCHost)
	log.Fatal(http.ListenAndServeTLS(gRPCHost,
		data.Path("x509/server_cert.pem"),
		data.Path("x509/server_key.pem"),
		nil,
	))
}
