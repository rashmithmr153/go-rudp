package rudp

import (
	"fmt"
	"math/rand"
)

func (c *RUDPConn) lossySendPacket(p *Packet) error {
	if rand.Intn(5) == 0 { // 20% chance
		fmt.Println("[DROP] Packet dropped, SeqNum:", p.SeqNum)
		return nil // pretend it was sent, but don't actually send
	}
	return c.sendPacket(p)
}
