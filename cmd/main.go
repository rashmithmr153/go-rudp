package main

import (
	"rudp"
	"sync"
)

func main() {
	ready := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		rudp.RunServer(ready)
	}()
    rudp.RunClient(ready)
	wg.Wait()

}
