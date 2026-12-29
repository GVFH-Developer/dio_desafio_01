package main

import (
	"fmt"
	"time"
)

func main() {
	var c chan string = make(chan string)

	go ping(c)
	go pong(c)
	go imprimir(c)

	var escreva string
	fmt.Scanln(&escreva)

}

func ping(c chan string) {
	for i := 0; i < 3; i++ {
		c <- "ping"
	}
}

func pong(c chan string) {
	for i := 0; i < 3; i++ {
		c <- "pong"

	}
}

func imprimir(c chan string) {
	for {
		msg := <-c
		fmt.Println(msg)
		time.Sleep(time.Second * 1)
	}
}
