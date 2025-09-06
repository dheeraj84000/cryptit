package main

import (
	"fmt"

	"github.com/dheeraj84000/cryptit/decrypt"
	"github.com/dheeraj84000/cryptit/encrypt"
)

func main() {

	//myText := "Kodekloud"

	myText := encrypt.Nimbus("KodeKloud")

	fmt.Println("The encrypted text is:- ", myText)

	fmt.Println("decryptted str is:-", decrypt.Nimbus(myText))

}
