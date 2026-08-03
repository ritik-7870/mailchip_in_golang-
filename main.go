package main

import "time"

// import "fmt"

type Recipient struct {
	Name  string
	Email string
}

func main() {

	recipientChannel := make(chan Recipient)

	go func() {

		loadRecipients("./email.csv", recipientChannel)
	}()
	go emailWorker(1, recipientChannel)
	// fmt.Println("Hello, World! Welcome to Go programming language.")

	time.Sleep(3 * time.Second)
}
