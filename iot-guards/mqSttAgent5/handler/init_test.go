package handler

import (
	"log"
	"testing"
)

func TestB(t *testing.T) {
	c := make(chan int, 1)
	for {
		select {
		case x := <-c:
			log.Print(x)
		default:
			c <- 1
		}
	}

}
