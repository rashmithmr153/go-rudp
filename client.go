package rudp

import (
	"fmt"
	"strings"
	"time"
)

func RunClient(ready chan struct{}) {

	<-ready
	client := &RUDPConn{}

	if err := client.Connect("localhost:42069"); err != nil {
		fmt.Println(err)
		return
	}
	data := []byte(strings.Repeat("Hello from client! This is a reliability test. \n", 5))

	if err := client.SendData(data); err != nil {
		fmt.Println(err)
		return
	}

	time.Sleep(200 * time.Millisecond)
	if err := client.Close(); err != nil {
		fmt.Println(err)
		return
	}
}
