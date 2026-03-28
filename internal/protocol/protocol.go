package protocol

import (
	"encoding/binary"
	"fmt"
)

type FrameType uint8

const (
	TypeJoin              FrameType = 0x01
	TypeData              FrameType = 0x02
	TypeSessionTerminated FrameType = 0x03
	TypeRoleAssigned      FrameType = 0x04
)

const HeaderSize = 3

const MaxFrameSize = ^uint16(0) // 64kb just enough

type RoleType uint8

const (
	RoleInitiator RoleType = 0x01
	RoleResponder RoleType = 0x02
)

type Frame struct {
	FrameType FrameType
	Payload   []byte
}

// encode — internal helper, use typed encode* functions
func encode(frameType FrameType, payload []byte) ([]byte, error) {
	if len(payload) > int(MaxFrameSize) {
		return nil, fmt.Errorf("payload too large: %d > %d", len(payload), MaxFrameSize)
	}

	buf := make([]byte, HeaderSize+len(payload))
	buf[0] = byte(frameType)
	binary.BigEndian.PutUint16(buf[1:3], uint16(len(payload)))
	copy(buf[3:], payload)
	return buf, nil
}

func DecodeFrame(payload []byte) (Frame, error) {
	if len(payload) < HeaderSize {
		return Frame{}, fmt.Errorf("frame too small: %d < %d", len(payload), HeaderSize)
	}

	frameType := FrameType(payload[0])

	switch frameType {
	case TypeJoin, TypeData, TypeSessionTerminated, TypeRoleAssigned:
	default:
		return Frame{}, fmt.Errorf("unknown frame type: %d", frameType)
	}

	length := binary.BigEndian.Uint16(payload[1:3])

	if len(payload) < HeaderSize+int(length) {
		return Frame{}, fmt.Errorf("frame truncated: %d < %d", len(payload), HeaderSize+int(length))
	}

	if len(payload) > HeaderSize+int(length) {
		return Frame{}, fmt.Errorf("frame too big: %d > %d", len(payload), HeaderSize+int(length))
	}

	return Frame{
		FrameType: frameType,
		Payload:   payload[HeaderSize : HeaderSize+length],
	}, nil
}

func EncodeRoleAssigned(role RoleType) ([]byte, error) {
	return encode(TypeRoleAssigned, []byte{byte(role)})
}

func EncodeJoin(roomID string) ([]byte, error) {
	return encode(TypeJoin, []byte(roomID))
}

func EncodeData(payload []byte) ([]byte, error) {
	return encode(TypeData, payload)
}

func EncodeSessionTerminated() ([]byte, error) {
	return encode(TypeSessionTerminated, nil)
}
