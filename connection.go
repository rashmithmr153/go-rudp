package rudp

import (
	"errors"
	"fmt"
	"net"
	"time"
)

type ConnState int

const (
	UnConnected ConnState = iota
	Connecting
	Connected
	DisConnecting
	Closed
)

type RUDPConn struct {
	Conn       *net.UDPConn
	State      ConnState
	NextSeqNum uint32
	Addr       *net.UDPAddr
	isDialed   bool
}

func (c *RUDPConn) Connect(addr string) error {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		c.State = UnConnected
		return err
	}
	c.Addr = udpAddr

	udpConn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		c.State = UnConnected
		return err
	}

	c.Conn = udpConn
	c.isDialed = true
	synPack := &Packet{
		Type:   PacketSYN,
		SeqNum: 0,
		Length: 0,
	}
	if err := c.sendPacket(synPack); err != nil {
		c.State = UnConnected
		return err
	}

	buf := make([]byte, 1024)
	var synAckPack *Packet
	n, err := c.Conn.Read(buf)
	if err != nil {
		c.State = UnConnected
		return err
	}
	if synAckPack, err = Deserialize(buf[:n]); err != nil {
		c.State = UnConnected
		return err
	}
	if synAckPack.Type != PacketSYNACK {
		c.State = UnConnected
		return errors.New("Connection not established  as no acknowledgement received")
	}

	ackPck := &Packet{
		Type: PacketACK,
	}

	if err := c.sendPacket(ackPck); err != nil {
		c.State = UnConnected
		return err
	}
	c.State = Connected
	return nil
}

func (c *RUDPConn) Listen(addr string, ready chan struct{}) error {
	reslvdAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return err
	}

	udpCon, err := net.ListenUDP("udp", reslvdAddr)
	if err != nil {
		c.State = UnConnected
		return err
	}
	c.Conn = udpCon
	close(ready)
	buf := make([]byte, 1024)
	n, clientAddr, err := c.Conn.ReadFromUDP(buf)
	if err != nil {
		c.State = UnConnected
		return err
	}

	c.Addr = clientAddr
	synkPack, err := Deserialize(buf[:n])
	if err != nil {
		c.State = UnConnected
		return err
	}

	if synkPack.Type != PacketSYN {
		c.State = UnConnected
		return errors.New("Connection not established as no SYN packet received")
	}

	synAckPck := &Packet{
		Type: PacketSYNACK,
	}
	if err := c.sendPacket(synAckPck); err != nil {
		c.State = UnConnected
		return err
	}

	n, clientAddr, err = c.Conn.ReadFromUDP(buf) // reuse same buf
	if err != nil {
		c.State = UnConnected
		return err
	}

	ackPck, err := Deserialize(buf[:n])
	if err != nil {
		c.State = UnConnected
		return err
	}

	if ackPck.Type != PacketACK {
		c.State = UnConnected
		return errors.New("Connection not established as not received Acknowledgment packet")
	}

	if clientAddr.String() != c.Addr.String() {
		c.State = UnConnected
		return errors.New("Acknowledment received from different address")
	}

	c.State = Connected
	return nil
}
func (c *RUDPConn) Close() error {
	c.State = DisConnecting
	finPak := &Packet{
		Type: PacketFIN,
	}
	if err := c.sendPacket(finPak); err != nil {
		return err
	}
	buf := make([]byte, 1024)
	n, _ := c.Conn.Read(buf)
	finAckPck, err := Deserialize(buf[:n])
	if err != nil {
		return err
	}
	if finAckPck.Type == PacketACK {
		fmt.Println("Connection closed")
		c.State = Closed
		return nil
	}
	return errors.New("acknowledgement not received for FIN packet")
}

func (c *RUDPConn) ReceiveData() ([]byte, error) {
	data := make([]byte, 1024)
	n, _, err := c.Conn.ReadFromUDP(data)
	if err != nil {
		c.State = Closed
		return nil, err
	}
	datPck, err := Deserialize(data[:n])
	if err != nil {
		//todo: send FIn pack
		c.State = Closed
		return nil, err
	}
	if datPck.Type == PacketFIN {

		finAck := &Packet{
			Type: PacketACK,
		}
		if err := c.sendPacket(finAck); err != nil {
			return nil, err
		}

		c.State = Closed
		return nil, errors.New("Connection closed by peer")
	}
	if datPck.Type != PacketDATA {
		c.State = Closed
		return nil, errors.New("Unrecognized data packets")
	}
	ackPck := &Packet{
		SeqNum: datPck.SeqNum,
		Type:   PacketACK,
	}

	if err := c.sendPacket(ackPck); err != nil {
		return nil, err
	}
	return datPck.Payload, nil
}

func (c *RUDPConn) SendData(data []byte) error {
	chunkSize := 512
	for i := 0; i < len(data); i += chunkSize {
		highbound := min(i+chunkSize, len(data))
		chunk := data[i:highbound]
	outer:
		for {

			datPck := &Packet{
				Type:    PacketDATA,
				SeqNum:  c.NextSeqNum,
				Length:  uint16(len(chunk)),
				Payload: chunk,
			}
			if err := c.lossySendPacket(datPck); err != nil {
				return err
			}

			timer := time.NewTimer(500 * time.Millisecond)

			ackChan := make(chan []byte, 1)

			go func() {
				buf := make([]byte, 1024)
				var n int
				if c.isDialed {
					n, _ = c.Conn.Read(buf)
				} else {
					n, _, _ = c.Conn.ReadFromUDP(buf)
				}
				ackChan <- buf[:n]
			}()

			select {
			case ackData := <-ackChan:
				ackDatapck, err := Deserialize(ackData)
				if err != nil {
					return err
				}
				if ackDatapck.SeqNum == c.NextSeqNum {
					c.NextSeqNum++
					break outer
				}
			case <-timer.C:
				continue
			}

		}
	}
	return nil
}

func (c *RUDPConn) sendPacket(p *Packet) error {
	data, err := p.Serialize()
	if err != nil {
		return err
	}
	if c.isDialed {
		_, err = c.Conn.Write(data)
	} else {
		_, err = c.Conn.WriteTo(data, c.Addr)
	}
	return err
}
