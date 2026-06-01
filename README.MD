# Go-RUDP

A custom reliable UDP protocol written in Go that turns standard, unreliable UDP sockets into a 100% reliable, ordered packet delivery stream — similar to TCP, built from scratch.

## What is this?

UDP is fast but unreliable — packets can be lost, duplicated, or arrive out of order. TCP solves this, but its internals are hidden inside the OS.

Go-RUDP reimplements TCP's core reliability mechanisms on top of raw UDP sockets, from the binary packet layout all the way up to connection teardown. The simulation deliberately drops 20% of packets to prove the protocol handles loss correctly.

## How it works

### Custom Binary Packet Layout

Every packet is serialized into raw bytes with a fixed header:

```
┌──────────────┬──────────────┬──────────────┬──────────────────┐
│ Packet Type  │ Sequence Num │ Payload Size │    Payload       │
│   (1 byte)   │   (4 bytes)  │   (2 bytes)  │    (N bytes)     │
└──────────────┴──────────────┴──────────────┴──────────────────┘
```

Packet types: `SYN`, `SYN-ACK`, `ACK`, `DATA`, `FIN`

All multi-byte fields are encoded in **big-endian** (network byte order).

### 3-Way Handshake

```
Client                  Server
  │─── SYN (Seq=0) ──────>│
  │<── SYN-ACK (Seq=0) ───│
  │─── ACK (Seq=1) ──────>│
  │       Connected        │
```

### Stop-and-Wait Reliability

1. Sender transmits a `DATA` packet with `Seq=N` and starts a 500ms timer
2. Receiver sends back `ACK` with `Seq=N`
3. If ACK arrives in time → increment SeqNum, send next packet
4. If timer expires → retransmit and restart timer

### Connection Teardown

```
Client                  Server
  │─── FIN ──────────────>│
  │<── ACK ───────────────│
  │       Closed           │
```

### State Machine

```
UnConnected → Connecting → Connected → DisConnecting → Closed
```

## Project Structure

```
rudp/
├── packet.go       # Packet struct, Serialize(), Deserialize()
├── connection.go   # RUDPConn, Connect, Listen, SendData, ReceiveData, Close
├── simulation.go   # lossySendPacket — 20% random drop simulation
├── server.go       # RunServer()
├── client.go       # RunClient()
└── cmd/
    └── main.go     # Wires server and client, runs simulation
```

## Running the Simulation

```bash
git clone https://github.com/rashmithmr153/go-rudp
cd go-rudp
go run ./cmd
```

### Example Output

```
[DROP] Packet dropped, SeqNum: 0
[DROP] Packet dropped, SeqNum: 0
Hello from client! This is a reliability test.
Hello from client! This is a reliability test.
[DROP] Packet dropped, SeqNum: 0
Hello from client! This is a reliability test.
Client disconnected cleanly
Connection closed
```

Packets are dropped but every chunk is retransmitted and delivered in order.

## Key Concepts Learned

- `encoding/binary` for network byte order serialization
- `net.DialUDP` vs `net.ListenUDP` and when to use `Write` vs `WriteTo`
- Stop-and-wait with Go channels and `select` for timeout handling
- Buffered channels to prevent goroutine leaks on retransmission
- Connection state machines

## Known Limitations

- **Stop-and-wait is slow** — one packet in flight at a time. A sliding window would improve throughput.
- **Stray goroutine race** — each retransmission spawns a new ACK-reader goroutine. A dedicated read-demux loop would fix this properly.
- **No checksum** — bit corruption is not detected. Adding CRC32 to the header would address this.

## Potential Extensions

- [ ] Sliding window for higher throughput
- [ ] CRC32 checksum field in packet header
- [ ] Single read-demux goroutine to eliminate race conditions
- [ ] 4-way FIN teardown matching TCP exactly