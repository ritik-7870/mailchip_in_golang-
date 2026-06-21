package main

// import "fmt"

type Recipient struct {
	Name  string
	Email string
}

func main() {

	 loadRecipients("./email.csv")
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return
	// }

	// fmt.Println("Hello, World! Welcome to Go programming language.")
}
