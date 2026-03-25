package main

import (
	"fmt"
	"time"
)

func greet(phrase string, doneChan chan bool) {
	fmt.Println(phrase)
	doneChan <- true
}
func delayGreeting(phrase string, doneChan chan bool) {
	time.Sleep(3 * time.Second)
	fmt.Println(phrase)
	doneChan <- true
	close(doneChan)
}
func main() {
	// dones := make([]chan bool, 6)
	done := make(chan bool)
	// dones[0] = make(chan bool)
go greet("hallo 1", done)
// dones[1] = make(chan bool)
go greet("hallo 2", done)
// dones[2] = make(chan bool)
go greet("hallo 3", done)
// dones[3] = make(chan bool)
go delayGreeting("hallo ini dari delay greeting 4",  done)
// dones[4] = make(chan bool)
go greet("hallo 5", done)
// dones[5] = make(chan bool)
go greet("hallo 6", done)


// fmt.Println(<-done)
// for  _, done := range dones{
// 	<- done
// }

for range done{
	// fmt.Println(doneChan)
}
}



