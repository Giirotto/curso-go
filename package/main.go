package main

import (
	"fmt"
	"module/assistant"

	"github.com/badoux/checkmail"
)

func main() {
	fmt.Println("Hello, World Main!")
	assistant.Escrever()

	errocheckmail := checkmail.ValidateFormat("123")
	fmt.Println("Erro checkmail: ", errocheckmail)
}
