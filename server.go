package rudp

import "fmt"

func RunServer(ready chan struct{}) {
	server := &RUDPConn{}

	server.Listen("localhost:42069", ready)
	for {
		data, err := server.ReceiveData()
		if err != nil {
			if err.Error() == "connection closed by peer" {
				fmt.Println("Client disconnected cleanly")
			} else {
				fmt.Println(err)
			}
			break
		}
		fmt.Println(string(data))
	}

}
