package encrypt

func Nimbus(str string) string {

	encrypttedStr := ""

	for _, c := range str {

		asciiCode := int(c)

		character := string(asciiCode + 3)

		encrypttedStr += character

	}

	return encrypttedStr

}
