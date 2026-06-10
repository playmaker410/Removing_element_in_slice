//REMOVING ELEMENT FORM A SLICE
// go dosent have a specified key word for removing element in a slice so we  use this method
// 1. splitting the slice into two.
// first part is the element before the target element you want to delet and second is one after the target you want to remove

package main

import "fmt"

func main() {
	softwares := []string{"vscode", "notepad", "java", "brave", "go"}
	languages := []string{"php", "c++", "notepad", "java", "brave", "go"}

	fmt.Println("Softwares before:", softwares)
	fmt.Println("Languages before:", languages)

	//removing  java and go because they are not sofware
	//"..." makes it add individually without it it will run error
	softwares = append(softwares[:2], softwares[3:]...)
	//note anyone you takes out has been removed and the values get new index
	softwares = append(softwares[:3], softwares[4:]...)

	fmt.Println(softwares)

	languages = append(languages[:2], languages[3:]...)
	languages = append(languages[:3], languages[4:]...)
	fmt.Println(languages)

}
