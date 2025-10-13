package encoding

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
	"google.golang.org/protobuf/proto"
)

func TestSimpleMessage_MarshalProto(t *testing.T) {
	tests := []struct {
		name string
		msg  SimpleMessage
	}{
		{
			name: "empty message",
			msg: SimpleMessage{
				&mypackagev1.SimpleMessage{},
			},
		},
		{
			name: "scalar fields",
			msg: SimpleMessage{
				&mypackagev1.SimpleMessage{
					Id:            42,
					Timestamp:     time.Now().Unix(),
					Count:         42,
					Size:          69,
					Sint32Value:   -420,
					Sint64Value:   -2,
					BoolValue:     true,
					Fixed64Value:  64,
					Sfixed64Value: 32,
					DoubleValue:   3.2,
					Fixed32Value:  64,
					Sfixed32Value: 32,
					FloatValue:    3.2,
					SimpleEnum:    mypackagev1.SimpleEnum_SIMPLE_ENUM_VALUE_2,
					// I know, but scalars! :D
					StringValue: "foo",
					BytesValue:  []byte{1, 2, 3},
				},
			},
		},
		{
			name: "repeated fields",
			msg: SimpleMessage{
				&mypackagev1.SimpleMessage{
					RepeatedInt32:   []int32{1, 2, 3},
					RepeatedFixed64: []uint64{1, 2, 3},
					RepeatedString:  []string{"", "1", "2", "3"},
					NotPackedInt32:  []int32{0, 1, 2, 3},
					RepeatedEnum: []mypackagev1.SimpleEnum{
						mypackagev1.SimpleEnum_SIMPLE_ENUM_UNSPECIFIED,
						mypackagev1.SimpleEnum_SIMPLE_ENUM_VALUE_1,
						mypackagev1.SimpleEnum_SIMPLE_ENUM_VALUE_2,
					},
				},
			},
		},
		{
			name: "submessage",
			msg: SimpleMessage{
				&mypackagev1.SimpleMessage{
					SubMessage: &mypackagev1.SubMessage{
						SubId: 69,
						SubMessage: &mypackagev1.SubMessage_SubMessage{
							SubId: 42,
						},
					},
				},
			},
		},
		{
			name: "map",
			msg: SimpleMessage{
				&mypackagev1.SimpleMessage{
					MapStringString: map[string]string{
						"foo1": "bar1",
						"foo2": "bar2",
					},
					MapStringMsg: map[string]*mypackagev1.SubMessage{
						"foo1": {SubId: 69},
					},
				},
			},
		},
		{
			name: "oneOf: string",
			msg: SimpleMessage{&mypackagev1.SimpleMessage{
				OneofValue: &mypackagev1.SimpleMessage_OneofString{
					OneofString: "666",
				},
			}},
		},
		{
			name: "oneOf: submsg",
			msg: SimpleMessage{&mypackagev1.SimpleMessage{
				OneofValue: &mypackagev1.SimpleMessage_OneofSubMessage{
					OneofSubMessage: &mypackagev1.SubMessage{SubId: 666},
				},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.msg.MarshalProto()
			if err != nil {
				t.Fatalf("SimpleMessage.MarshalProto() error = %v", err)
			}
			want, err := proto.Marshal(tt.msg)
			if err != nil {
				t.Fatalf("proto.Marshal() error = %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("SimpleMessage.MarshalProto() got = \n%v, want = \n%v", hex.EncodeToString(got), hex.EncodeToString(want))
			}
			t.Logf("got = \n%s, want = \n%s",
				hex.EncodeToString(got),
				hex.EncodeToString(want),
			)
		})
	}
}

func TestSimpleMessage_UnmarshalProto(t *testing.T) {
	tests := []struct {
		name string
		want SimpleMessage
	}{
		{
			name: "empty message",
			want: SimpleMessage{&mypackagev1.SimpleMessage{}},
		},
		{
			name: "scalar types",
			want: SimpleMessage{&mypackagev1.SimpleMessage{
				Id:            42,
				Timestamp:     time.Date(2025, 1, 1, 1, 2, 3, 0, time.UTC).Unix(),
				Count:         42,
				Size:          69,
				Sint32Value:   -420,
				Sint64Value:   -2,
				BoolValue:     true,
				Fixed64Value:  64,
				Sfixed64Value: 32,
				DoubleValue:   3.2,
				Fixed32Value:  64,
				Sfixed32Value: 32,
				FloatValue:    3.2,
				StringValue:   "foo",
				BytesValue:    []byte{1, 2, 3},
				SimpleEnum:    mypackagev1.SimpleEnum_SIMPLE_ENUM_VALUE_2,
			}},
		},
		{
			name: "repeated types",
			want: SimpleMessage{&mypackagev1.SimpleMessage{
				RepeatedInt32:   []int32{1, 2, 3},
				RepeatedFixed64: []uint64{1, 2, 3},
				RepeatedString:  []string{"", "1", "2", "3"},
				NotPackedInt32:  []int32{0, 1, 2, 3},
				RepeatedEnum: []mypackagev1.SimpleEnum{
					mypackagev1.SimpleEnum_SIMPLE_ENUM_UNSPECIFIED,
					mypackagev1.SimpleEnum_SIMPLE_ENUM_VALUE_1,
					mypackagev1.SimpleEnum_SIMPLE_ENUM_VALUE_2,
				},
			}},
		},
		{
			name: "submessage",
			want: SimpleMessage{
				&mypackagev1.SimpleMessage{
					SubMessage: &mypackagev1.SubMessage{
						SubId: 69,
						SubMessage: &mypackagev1.SubMessage_SubMessage{
							SubId: 42,
						},
					},
				},
			},
		},
		{
			name: "map",
			want: SimpleMessage{
				&mypackagev1.SimpleMessage{
					MapStringString: map[string]string{
						"foo1": "bar1",
						"foo2": "bar2",
					},
					MapStringMsg: map[string]*mypackagev1.SubMessage{
						"foo1": {SubId: 69},
					},
				},
			},
		},
		{
			name: "oneOf: string",
			want: SimpleMessage{&mypackagev1.SimpleMessage{
				OneofValue: &mypackagev1.SimpleMessage_OneofString{
					OneofString: "666",
				},
			}},
		},
		{
			name: "oneOf: submsg",
			want: SimpleMessage{&mypackagev1.SimpleMessage{
				OneofValue: &mypackagev1.SimpleMessage_OneofSubMessage{
					OneofSubMessage: &mypackagev1.SubMessage{SubId: 666},
				},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := proto.Marshal(tt.want)
			if err != nil {
				t.Fatal(err)
			}
			var got SimpleMessage
			if err := got.UnmarshalProto(b); err != nil {
				t.Fatalf("UnmarshalProto() error = %v", err)
			}
			if !proto.Equal(got, tt.want) {
				t.Fatalf("UnmarshalProto() got = \n%v, want = \n%v", got, tt.want)
			}
		})
	}
}

func TestSubMessage_UnmarshalProto(t *testing.T) {
	tests := []struct {
		name  string
		bytes []byte
		want  SubMessage
	}{
		{
			name:  "empty message",
			bytes: []byte{},
			want: SubMessage{
				&mypackagev1.SubMessage{},
			},
		},
		{
			name:  "subId",
			bytes: []byte{0x08, 0x2a},
			want: SubMessage{
				&mypackagev1.SubMessage{
					SubId: 42,
				},
			},
		},
		{
			name:  "subMsg",
			bytes: []byte{0x12, 0x02, 0x08, 0x45},
			want: SubMessage{
				&mypackagev1.SubMessage{
					SubMessage: &mypackagev1.SubMessage_SubMessage{
						SubId: 69,
					},
				},
			},
		},
		{
			name:  "both",
			bytes: []byte{0x08, 0x2a, 0x12, 0x02, 0x08, 0x45},
			want: SubMessage{
				&mypackagev1.SubMessage{
					SubId: 42,
					SubMessage: &mypackagev1.SubMessage_SubMessage{
						SubId: 69,
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got SubMessage
			if err := got.UnmarshalProto(tt.bytes); err != nil {
				t.Fatalf("UnmarshalProto() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("UnmarshalProto() got = \n%v, want = \n%v", got, tt.want)
			}
		})
	}
}
