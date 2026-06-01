package rudp

import (
	"bytes"
	"encoding/binary"
	"io"
)

type PacketType byte

const (
	PacketSYN    PacketType = 1
	PacketSYNACK PacketType = 2
	PacketACK    PacketType = 3
	PacketDATA   PacketType = 4
	PacketFIN    PacketType = 5
)

type Packet struct {
	Type    PacketType
	SeqNum  uint32
	Length  uint16
	Payload []byte
}

func (P *Packet) Serialize() ([]byte, error) {
	buf := bytes.NewBuffer(nil)

	if err := binary.Write(buf, binary.BigEndian, P.Type); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.BigEndian, P.SeqNum); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.BigEndian, P.Length); err != nil {
		return nil, err
	}

	if _, err := buf.Write(P.Payload); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
func Deserialize(data []byte) (*Packet, error) {

	// create a reader from data
	buf := bytes.NewReader(data)
	var pktType PacketType

	if err := binary.Read(buf, binary.BigEndian, &pktType); err != nil {
		return nil, err
	}
	var seqNum uint32
	if err := binary.Read(buf, binary.BigEndian, &seqNum); err != nil {
		return nil, err
	}
	var length uint16
	if err := binary.Read(buf, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	payload := make([]byte, length)
	io.ReadFull(buf, payload)
	return &Packet{
		Type:    pktType,
		SeqNum:  seqNum,
		Length:  length,
		Payload: payload,
	}, nil
}
