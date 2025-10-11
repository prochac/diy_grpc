package encoding

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"

	mypackagev1 "github.com/prochac/diy_grpc/gen/proto/go/mypackage/v1"
)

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

	// ID          int32  //  = 1;
	// Timestamp   int64  //  = 2;
	// Count       uint32 //  = 3;
	// Size        uint64 //  = 4;
	// SInt32Value int32  //  = 5; sint32
	// SInt64Value int64  //  = 6; sint64
	// BoolValue   bool   //  = 7;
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
	_ = StringField(&buf, 14, s.StringValue)
	_ = BytesField(&buf, 15, s.BytesValue)
	_ = RepeatedInt32Field(&buf, 16, s.RepeatedInt32, true)
	_ = RepeatedFixed64Field(&buf, 17, s.RepeatedFixed64)
	_ = RepeatedStringField(&buf, 18, s.RepeatedString)
	_ = RepeatedInt32Field(&buf, 19, s.NotPackedInt32, false)

	// Submessage
	if s.SubMessage != nil {
		subMsg := SubMessage{SubMessage: s.SubMessage}
		b, err := subMsg.MarshalProto()
		if err != nil {
			return nil, err
		}
		_ = BytesField(&buf, 20, b)
	}
	if s.MapStringString != nil {
		for k, v := range s.MapStringString {
			var msgBuf bytes.Buffer
			_ = StringField(&msgBuf, 1, k)
			_ = StringField(&msgBuf, 2, v)
			_ = BytesField(&buf, 21, msgBuf.Bytes())
		}
	}
	if s.OneofValue != nil {
		switch v := s.OneofValue.(type) {
		case *mypackagev1.SimpleMessage_OneofString:
			_ = StringField(&buf, 22, v.OneofString)
		case *mypackagev1.SimpleMessage_OneofSubMessage:
			b, err := SubMessage{SubMessage: v.OneofSubMessage}.MarshalProto()
			if err != nil {
				return nil, err
			}
			_ = BytesField(&buf, 23, b)
		}
	}

	// VARINT
	_ = Int32Field(&buf, 24, int32(s.SimpleEnum), false)
	// LEN PACKED
	var renum []int32
	for _, e := range s.RepeatedEnum {
		renum = append(renum, int32(e))
	}
	_ = RepeatedInt32Field(&buf, 25, renum, true)
	return buf.Bytes(), nil
}

type SubMessage struct {
	*mypackagev1.SubMessage
}

func (s SubMessage) MarshalProto() ([]byte, error) {
	var msgBuf bytes.Buffer
	_ = Int32Field(&msgBuf, 1, s.SubMessage.SubId, false)
	if s.SubMessage.SubMessage != nil {
		subMsg := SubSubMessage{SubMessage_SubMessage: s.SubMessage.SubMessage}
		b, err := subMsg.MarshalProto()
		if err != nil {
			return nil, err
		}
		_ = BytesField(&msgBuf, 2, b)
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
		tag, wt := getPrefix(b[0])
		b = b[1:]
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
		tag, wt := getPrefix(b[0])
		b = b[1:]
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

func Int32Field(w io.Writer, tag uint8, value int32, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func Int64Field(w io.Writer, tag uint8, value int64, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func UInt32Field(w io.Writer, tag uint8, value uint32, wantZero bool) error {
	return varint(w, tag, uint64(value), wantZero)
}

func UInt64Field(w io.Writer, tag uint8, value uint64, wantZero bool) error {
	return varint(w, tag, value, wantZero)
}

func SInt32Field(w io.Writer, tag uint8, value int32) error {
	return svarint(w, tag, int64(value))
}

func SInt64Field(w io.Writer, tag uint8, value int64) error {
	return svarint(w, tag, value)
}

func BoolField(w io.Writer, tag uint8, value bool, wantZero bool) error {
	v := uint64(0)
	if value {
		v = 1
	}
	return varint(w, tag, v, wantZero)
}

func varint(w io.Writer, tag uint8, value uint64, wantZero bool) error {
	if !wantZero && value == 0 {
		return nil
	}
	if err := prefix(w, tag, VarInt); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendUvarint(nil, value)); err != nil {
		return err
	}
	return nil
}

func svarint(w io.Writer, tag uint8, value int64) error {
	if value == 0 {
		return nil
	}
	if err := prefix(w, tag, VarInt); err != nil {
		return err
	}
	if _, err := w.Write(binary.AppendVarint(nil, value)); err != nil {
		return err
	}
	return nil
}

func Fixed64Field(w io.Writer, tag uint8, value uint64) error {
	return fixed64(w, tag, value)
}

func SFixed64Field(w io.Writer, tag uint8, value int64) error {
	return fixed64(w, tag, uint64(value))
}

func DoubleField(w io.Writer, tag uint8, value float64) error {
	return fixed64(w, tag, math.Float64bits(value))
}

func fixed64(w io.Writer, tag uint8, value uint64) error {
	if value == 0 {
		return nil
	}
	if err := prefix(w, tag, Fixed64); err != nil {
		return err
	}
	if _, err := w.Write(binary.LittleEndian.AppendUint64(nil, value)); err != nil {
		return err
	}
	return nil
}

func Fixed32Field(w io.Writer, tag uint8, value uint32) error {
	return fixed32(w, tag, value)
}

func SFixed32Field(w io.Writer, tag uint8, value int32) error {
	return fixed32(w, tag, uint32(value))
}

func FloatField(w io.Writer, tag uint8, value float32) error {
	return fixed32(w, tag, math.Float32bits(value))
}

func fixed32(w io.Writer, tag uint8, value uint32) error {
	if value == 0 {
		return nil
	}
	if err := prefix(w, tag, Fixed32); err != nil {
		return err
	}
	if _, err := w.Write(binary.LittleEndian.AppendUint32(nil, value)); err != nil {
		return err
	}
	return nil
}

func StringField(w io.Writer, tag uint8, value string) error {
	return BytesField(w, tag, []byte(value))
}

func BytesField(w io.Writer, tag uint8, value []byte) error {
	if len(value) == 0 {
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

func RepeatedInt32Field(w io.Writer, tag uint8, value []int32, packed bool) error {
	if !packed {
		for _, v := range value {
			if err := Int32Field(w, tag, v, true); err != nil {
				return err
			}
		}
		return nil
	}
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

func RepeatedFixed64Field(w io.Writer, tag uint8, value []uint64) error {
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

func RepeatedStringField(w io.Writer, tag uint8, value []string) error {
	if len(value) == 0 {
		return nil
	}
	for _, s := range value {
		if err := prefix(w, tag, Len); err != nil {
			return err
		}
		if _, err := w.Write(binary.AppendUvarint(nil, uint64(len(s)))); err != nil {
			return err
		}
		if _, err := w.Write([]byte(s)); err != nil {
			return err
		}
	}
	return nil
}

const (
	tagBitShift = 3
	tagMask     = (1 << tagBitShift) - 1
)

func prefix(w io.Writer, tag uint8, wt wireType) error {
	_, err := w.Write(binary.AppendUvarint(nil, uint64((tag)<<tagBitShift|uint8(wt))))
	return err
}

func getPrefix(i uint8) (tag uint8, wt wireType) {
	return i >> tagBitShift, wireType(i & tagMask)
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
