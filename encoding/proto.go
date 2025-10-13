package encoding

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
)

type varintTypes interface {
	~int32 | ~int64 | ~uint32 | ~uint64
}

type svarintTypes interface {
	~int32 | ~int64
}

type fixed64Types interface {
	~int64 | ~uint64 // | ~float64
}

type fixed32Types interface {
	~int32 | ~uint32 // | ~float32
}

// Unmarshal parses the Protocol Buffers-encoded data and stores the result in
// the value pointed to by v.
func Unmarshal(data []byte, v any) error {
	um, ok := v.(Unmarshaler)
	if !ok {
		return errors.New("not a Unmarshaler")
	}
	return um.UnmarshalProto(data)
}

// Marshal returns the Protocol buffers encoding of v.
func Marshal(v any) ([]byte, error) {
	m, ok := v.(Marshaler)
	if !ok {
		return nil, errors.New("not a Marshaler")
	}
	return m.MarshalProto()
}

// Marshaler is the interface implemented by types that can marshal themselves
// into valid Protocol Buffers message.
type Marshaler interface {
	MarshalProto() ([]byte, error)
}

// Unmarshaler is the interface implemented by types that can unmarshal a
// Protocol Buffers description of themselves. The input can be assumed to be a
// valid encoding of a Protocol Buffers value. UnmarshalProto must copy the
// Protocol Buffers data if it wishes to retain the data after returning.
type Unmarshaler interface {
	UnmarshalProto([]byte) error
}

type SimpleMessage struct {
	*mypackagev1.SimpleMessage
}

func (s SimpleMessage) MarshalProto() ([]byte, error) {
	var buf bytes.Buffer
	// VARINT
	_ = Int32Field(&buf, 1, s.Id, false)
	_ = Int64Field(&buf, 2, s.Timestamp, false)
	_ = UInt32Field(&buf, 3, s.Count, false)
	_ = UInt64Field(&buf, 4, s.Size, false)
	_ = SInt32Field(&buf, 5, s.Sint32Value)
	_ = SInt64Field(&buf, 6, s.Sint64Value)
	_ = BoolField(&buf, 7, s.BoolValue, false)
	// I64
	_ = Fixed64Field(&buf, 8, s.Fixed64Value)
	_ = SFixed64Field(&buf, 9, s.Sfixed64Value)
	_ = DoubleField(&buf, 10, s.DoubleValue)
	// I32
	_ = Fixed32Field(&buf, 11, s.Fixed32Value)
	_ = SFixed32Field(&buf, 12, s.Sfixed32Value)
	_ = FloatField(&buf, 13, s.FloatValue)
	// LEN
	_ = StringField(&buf, 14, s.StringValue, false)
	_ = BytesField(&buf, 15, s.BytesValue, false)
	_ = RepeatedInt32Field(&buf, 16, s.RepeatedInt32)
	_ = RepeatedFixed64Field(&buf, 17, s.RepeatedFixed64)
	_ = RepeatedUnpackedField(&buf, 18, s.RepeatedString, StringField)
	_ = RepeatedUnpackedField(&buf, 19, s.NotPackedInt32, Int32Field)

	// Submessage
	_ = MessageField(&buf, 20, SubMessage{SubMessage: s.SubMessage})
	_ = MapField(&buf, 21, s.MapStringString, StringField, StringField)
	_ = MapField(&buf, 666, s.MapStringMsg, StringField, func(w io.Writer, tag uint64, value *mypackagev1.SubMessage, wantZero bool) error {
		b, _ := SubMessage{SubMessage: value}.MarshalProto()
		return BytesField(w, tag, b, wantZero)
	})

	if s.OneofValue != nil {
		switch v := s.OneofValue.(type) {
		case *mypackagev1.SimpleMessage_OneofString:
			_ = StringField(&buf, 22, v.OneofString, false)
		case *mypackagev1.SimpleMessage_OneofSubMessage:
			_ = MessageField(&buf, 23, SubMessage{SubMessage: v.OneofSubMessage})
		}
	}

	// VARINT
	_ = Int32Field(&buf, 24, int32(s.SimpleEnum), false)
	// LEN PACKED
	// _ = RepeatedUnpackedField(&buf, 25, s.RepeatedEnum, Int32Field)
	var renum []int32
	for _, e := range s.RepeatedEnum {
		renum = append(renum, int32(e))
	}
	_ = RepeatedInt32Field(&buf, 25, renum)

	return buf.Bytes(), nil
}

func (s *SimpleMessage) UnmarshalProto(b []byte) error {
	if s.SimpleMessage == nil {
		s.SimpleMessage = &mypackagev1.SimpleMessage{}
	}
	for {
		if len(b) == 0 {
			return nil
		}
		var tag uint64
		var wt wireType
		tag, wt, b = getPrefix(b)
		switch tag {
		case 1: // int32
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseUvarint(b, &s.Id)
			if err != nil {
				return err
			}
			b = b[n:]
		case 2: // int64
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseUvarint(b, &s.Timestamp)
			if err != nil {
				return err
			}
			b = b[n:]
		case 3: // uint32
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseUvarint(b, &s.Count)
			if err != nil {
				return err
			}
			b = b[n:]
		case 4: // uint64
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseUvarint(b, &s.Size)
			if err != nil {
				return err
			}
			b = b[n:]
		case 5: // sint32
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseVarint(b, &s.Sint32Value)
			if err != nil {
				return err
			}
			b = b[n:]
		case 6: // sint64
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseVarint(b, &s.Sint64Value)
			if err != nil {
				return err
			}
			b = b[n:]
		case 7: // bool
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			var x int64
			n, err := parseUvarint(b, &x)
			if err != nil {
				return err
			}
			b = b[n:]
			s.BoolValue = x != 0
		case 8: // fixed64
			if wt != Fixed64 {
				return errors.New("invalid tag type")
			}
			n, err := parseFixed64(b, &s.Fixed64Value)
			if err != nil {
				return err
			}
			b = b[n:]
		case 9: // sfixed64
			if wt != Fixed64 {
				return errors.New("invalid tag type")
			}
			n, err := parseFixed64(b, &s.Sfixed64Value)
			if err != nil {
				return err
			}
			b = b[n:]
		case 10: // double
			if wt != Fixed64 {
				return errors.New("invalid tag type")
			}
			var ui64 uint64
			n, err := parseFixed64(b, &ui64)
			if err != nil {
				return err
			}
			b = b[n:]
			s.DoubleValue = math.Float64frombits(ui64)
		case 11: // fixed32
			if wt != Fixed32 {
				return errors.New("invalid tag type")
			}
			n, err := parseFixed32(b, &s.Fixed32Value)
			if err != nil {
				return err
			}
			b = b[n:]
		case 12: // sfixed32
			if wt != Fixed32 {
				return errors.New("invalid tag type")
			}
			n, err := parseFixed32(b, &s.Sfixed32Value)
			if err != nil {
				return err
			}
			b = b[n:]
		case 13: // float
			if wt != Fixed32 {
				return errors.New("invalid tag type")
			}
			var ui32 uint32
			n, err := parseFixed32(b, &ui32)
			if err != nil {
				return err
			}
			b = b[n:]
			s.FloatValue = math.Float32frombits(ui32)
		case 14: // string
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			s.StringValue = string(data)
		case 15: // bytes
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			s.BytesValue = data
		case 16: // repeated i32; packed
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			var i32s []int32
			for len(data) > 0 {
				var i32 int32
				n, err := parseUvarint(data, &i32)
				if err != nil {
					return err
				}
				data = data[n:]
				i32s = append(i32s, i32)
			}
			s.RepeatedInt32 = i32s
		case 17: // repeated fixed64; packed
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			var i32s []uint64
			for i := 0; i < len(data); i += 8 {
				var i32 uint64
				if _, err := parseFixed64(data[i:], &i32); err != nil {
					return err
				}
				i32s = append(i32s, i32)
			}
			s.RepeatedFixed64 = i32s
		case 18: // repeated string
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			s.RepeatedString = append(s.RepeatedString, string(data))
		case 19: // unpacked i32
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			var i32 int32
			n, err := parseUvarint(b, &i32)
			if err != nil {
				return err
			}
			b = b[n:]
			s.NotPackedInt32 = append(s.NotPackedInt32, i32)
		case 20: // message
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			var msg SubMessage
			if err := msg.UnmarshalProto(data); err != nil {
				return err
			}
			s.SubMessage = msg.SubMessage
		case 21: // map<string>string
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			key, value, err := getMapStructStringString(data)
			if err != nil {
				return err
			}
			if s.MapStringString == nil {
				s.MapStringString = make(map[string]string)
			}
			s.MapStringString[key] = value
		case 666: // map<string>SubMessage
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			key, value, err := getMapStructStringStruct(data)
			if err != nil {
				return err
			}
			if s.MapStringMsg == nil {
				s.MapStringMsg = make(map[string]*mypackagev1.SubMessage)
			}
			s.MapStringMsg[key] = value
		case 22: // string
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			s.OneofValue = &mypackagev1.SimpleMessage_OneofString{
				OneofString: string(data),
			}
		case 23: // message<SubMessage>
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			var msg SubMessage
			if err := msg.UnmarshalProto(data); err != nil {
				return err
			}
			s.OneofValue = &mypackagev1.SimpleMessage_OneofSubMessage{
				OneofSubMessage: msg.SubMessage,
			}
		case 24: // enum
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseUvarint(b, &s.SimpleEnum)
			if err != nil {
				return err
			}
			b = b[n:]
		case 25: // repeated enum
			if wt != Len {
				return errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			var enums []mypackagev1.SimpleEnum
			for len(data) > 0 {
				var e mypackagev1.SimpleEnum
				n, err := parseUvarint(data, &e)
				if err != nil {
					return err
				}
				data = data[n:]
				enums = append(enums, e)
			}
			s.RepeatedEnum = enums
		default:
			return errors.New("SimpleMessage.UnmarshalProto: invalid tag")
		}
	}
}

func getMapStructStringString(b []byte) (string, string, error) {
	var (
		key   string
		value string
	)
	for {
		if len(b) == 0 {
			return key, value, nil
		}
		var tag uint64
		var wt wireType
		tag, wt, b = getPrefix(b)
		switch tag {
		case 1:
			if wt != Len {
				return "", "", errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return "", "", err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			key = string(data)
		case 2:
			if wt != Len {
				return "", "", errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return "", "", err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			value = string(data)
		default:
			return "", "", errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid tag")
		}
	}
}

func getMapStructStringStruct(b []byte) (string, *mypackagev1.SubMessage, error) {
	var (
		key   string
		value *mypackagev1.SubMessage
	)
	for {
		if len(b) == 0 {
			return key, value, nil
		}
		var tag uint64
		var wt wireType
		tag, wt, b = getPrefix(b)
		switch tag {
		case 1:
			if wt != Len {
				return "", nil, errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return "", nil, err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			key = string(data)
		case 2:
			if wt != Len {
				return "", nil, errors.New("invalid tag type")
			}
			var l uint64
			n, err := parseUvarint(b, &l)
			if err != nil {
				return "", nil, err
			}
			data := b[n : n+int(l)]
			b = b[n+int(l):]
			var msg SubMessage
			if err := msg.UnmarshalProto(data); err != nil {
				return "", nil, err
			}
			value = msg.SubMessage
		default:
			return "", nil, errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid tag")
		}
	}
}

func parseVarint[T svarintTypes](b []byte, dst *T) (int, error) {
	v, n := binary.Varint(b)
	if n <= 0 {
		return 0, errors.New("SimpleMessage.UnmarshalProto: invalid length")
	}
	*dst = T(v)
	return n, nil
}

func parseUvarint[T varintTypes](b []byte, dst *T) (int, error) {
	v, n := binary.Uvarint(b)
	if n <= 0 {
		return 0, errors.New("invalid uvarint length")
	}
	*dst = T(v)
	return n, nil
}

func parseFixed64[T fixed64Types](b []byte, dst *T) (int, error) {
	*dst = T(binary.LittleEndian.Uint64(b))
	return 8, nil
}

func parseFixed32[T fixed32Types](b []byte, dst *T) (int, error) {
	*dst = T(binary.LittleEndian.Uint32(b))
	return 4, nil
}

func MessageField(w io.Writer, tag uint64, m Marshaler) error {
	if m == nil {
		return nil
	}
	b, err := m.MarshalProto()
	if err != nil {
		return err
	}
	return BytesField(w, tag, b, false)
}

func MapField[M ~map[K]V, K comparable, V any](w io.Writer, tag uint64, m M,
	keyEncode func(w io.Writer, tag uint64, value K, wantZero bool) error,
	valEncode func(w io.Writer, tag uint64, value V, wantZero bool) error,
) error {
	for k, v := range m {
		var msgBuf bytes.Buffer
		_ = keyEncode(&msgBuf, 1, k, true)
		_ = valEncode(&msgBuf, 2, v, true)
		_ = BytesField(w, tag, msgBuf.Bytes(), false)
	}
	return nil
}

type SubMessage struct {
	*mypackagev1.SubMessage
}

func (s SubMessage) MarshalProto() ([]byte, error) {
	if s.SubMessage == nil {
		return nil, nil
	}
	var msgBuf bytes.Buffer
	_ = Int32Field(&msgBuf, 1, s.SubId, false)
	if s.SubMessage.SubMessage != nil {
		subMsg := SubSubMessage{SubMessage_SubMessage: s.SubMessage.SubMessage}
		b, err := subMsg.MarshalProto()
		if err != nil {
			return nil, err
		}
		_ = BytesField(&msgBuf, 2, b, false)
	}
	return msgBuf.Bytes(), nil
}

func (s *SubMessage) UnmarshalProto(b []byte) error {
	if s.SubMessage == nil {
		s.SubMessage = &mypackagev1.SubMessage{}
	}
	for {
		if len(b) == 0 {
			return nil
		}
		var tag uint64
		var wt wireType
		tag, wt, b = getPrefix(b)
		switch tag {
		case 1:
			if wt != VarInt {
				return errors.New("invalid tag type")
			}
			n, err := parseUvarint(b, &s.SubId)
			if err != nil {
				return err
			}
			b = b[n:]
		case 2:
			if wt != Len {
				return errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid tag")
			}
			msgLen, n := binary.Uvarint(b)
			if n <= 0 {
				return errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid length")
			}
			b = b[n:]
			msgBytes := b[:msgLen]
			b = b[msgLen:]
			var subMsg SubSubMessage
			if err := subMsg.UnmarshalProto(msgBytes); err != nil {
				return err
			}
			s.SubMessage.SubMessage = subMsg.SubMessage_SubMessage
		default:
			return errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid tag")
		}
	}
}

type SubSubMessage struct {
	*mypackagev1.SubMessage_SubMessage
}

func (s SubSubMessage) MarshalProto() ([]byte, error) {
	var buf bytes.Buffer
	err := Int32Field(&buf, 1, s.SubId, false)
	return buf.Bytes(), err
}

func (s *SubSubMessage) UnmarshalProto(b []byte) error {
	if s.SubMessage_SubMessage == nil {
		s.SubMessage_SubMessage = &mypackagev1.SubMessage_SubMessage{}
	}
	for {
		if len(b) == 0 {
			return nil
		}
		var tag uint64
		var wt wireType
		tag, wt, b = getPrefix(b)
		switch tag {
		case 1:
			if wt != VarInt {
				return errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid tag")
			}
			subID, n := binary.Uvarint(b)
			if n <= 0 {
				return errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid length")
			}
			b = b[n:]
			s.SubId = int32(subID)
		default:
			return errors.New("mypackagev1.SubMessage.UnmarshalProto: invalid tag")
		}
	}
}

func Int32Field[T ~int32](w io.Writer, tag uint64, value T, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func Int64Field[T ~int64](w io.Writer, tag uint64, value T, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func UInt32Field[T ~uint32](w io.Writer, tag uint64, value T, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func UInt64Field[T ~uint64](w io.Writer, tag uint64, value T, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func BoolField[T ~bool](w io.Writer, tag uint64, value T, wantZero bool) error {
	v := uint64(0)
	if value {
		v = 1
	}
	return varint(w, tag, v, wantZero)
}

func varint[T varintTypes](w io.Writer, tag uint64, value T, wantZero bool) error {
	if !wantZero && value == 0 {
		return nil
	}
	if err := prefix(w, tag, VarInt); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendUvarint(nil, uint64(value))); err != nil {
		return err
	}
	return nil
}

func SInt32Field[T ~int32](w io.Writer, tag uint64, value T) error {
	return svarint(w, tag, int64(value))
}

func SInt64Field[T ~int64](w io.Writer, tag uint64, value T) error {
	return svarint(w, tag, int64(value))
}

func svarint[T svarintTypes](w io.Writer, tag uint64, value T) error {
	if value == 0 {
		return nil
	}
	if err := prefix(w, tag, VarInt); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendVarint(nil, int64(value))); err != nil {
		return err
	}
	return nil
}

func Fixed64Field[T ~uint64](w io.Writer, tag uint64, value T) error {
	return fixed64(w, tag, uint64(value))
}

func SFixed64Field[T ~int64](w io.Writer, tag uint64, value T) error {
	return fixed64(w, tag, uint64(value))
}

func DoubleField[T ~float64](w io.Writer, tag uint64, value T) error {
	return fixed64(w, tag, math.Float64bits(float64(value)))
}

func fixed64[T fixed64Types](w io.Writer, tag uint64, value T) error {
	if value == 0 {
		return nil
	}
	if err := prefix(w, tag, Fixed64); err != nil {
		return err
	}
	if _, err := w.Write(binary.LittleEndian.AppendUint64(nil, uint64(value))); err != nil {
		return err
	}
	return nil
}

func Fixed32Field[T ~uint32](w io.Writer, tag uint64, value T) error {
	return fixed32(w, tag, uint32(value))
}

func SFixed32Field[T ~int32](w io.Writer, tag uint64, value T) error {
	return fixed32(w, tag, uint32(value))
}

func FloatField[T ~float32](w io.Writer, tag uint64, value T) error {
	return fixed32(w, tag, math.Float32bits(float32(value)))
}

func fixed32[T fixed32Types](w io.Writer, tag uint64, value T) error {
	if value == 0 {
		return nil
	}
	if err := prefix(w, tag, Fixed32); err != nil {
		return err
	}
	if _, err := w.Write(binary.LittleEndian.AppendUint32(nil, uint32(value))); err != nil {
		return err
	}
	return nil
}

func StringField[T ~string](w io.Writer, tag uint64, value T, wantZero bool) error {
	return BytesField(w, tag, []byte(value), wantZero)
}

func BytesField[T ~[]byte](w io.Writer, tag uint64, value T, wantZero bool) error {
	if !wantZero && len(value) == 0 {
		return nil
	}
	if err := prefix(w, tag, Len); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendUvarint(nil, uint64(len(value)))); err != nil {
		return err
	}
	_, err := w.Write(value)
	return err
}

func RepeatedInt32Field[S ~[]T, T ~int32](w io.Writer, tag uint64, value S) error {
	if len(value) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for _, v := range value {
		buf.Write(binary.AppendUvarint(nil, uint64(v)))
	}
	if err := prefix(w, tag, Len); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendUvarint(nil, uint64(buf.Len()))); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

func RepeatedFixed64Field(w io.Writer, tag uint64, value []uint64) error {
	if len(value) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for _, v := range value {
		buf.Write(binary.LittleEndian.AppendUint64(nil, v))
	}
	if err := prefix(w, tag, Len); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendUvarint(nil, uint64(buf.Len()))); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

func RepeatedUnpackedField[S ~[]E, E any](w io.Writer, tag uint64, value S,
	fn func(w io.Writer, tag uint64, value E, wantZero bool) error,
) error {
	for _, v := range value {
		if err := fn(w, tag, v, true); err != nil {
			return err
		}
	}
	return nil
}

const (
	tagBitShift = 3
	tagMask     = (1 << tagBitShift) - 1
)

func prefix(w io.Writer, tag uint64, wt wireType) error {
	_, err := w.Write(binary.AppendUvarint(nil, (tag)<<tagBitShift|uint64(wt)))
	return err
}

func getPrefix(b []byte) (tag uint64, wt wireType, rest []byte) {
	rawTag, n := binary.Uvarint(b)
	return rawTag >> tagBitShift, wireType(rawTag & tagMask), b[n:]
}

type wireType int

const (
	VarInt wireType = iota
	Fixed64
	Len
	_ // deprecated SGroup
	_ // deprecated EGroups
	Fixed32
)
