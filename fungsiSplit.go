package main

import (
	"fmt"
	"os"
	"strings"
)

func main(){
	isiFile, error := os.ReadFile("ujiCoba.cpp")
	if error != nil{
		fmt.Print("File tidak ditemukan!")
		return
	}
	
	fmt.Println(string(isiFile))
	kata := strings.FieldsFunc(string(isiFile),func(rune) bool){
		return r == "(" || r == ")"
	}

	fmt.Printf("%q\n", kata)
	
	// j := len(kata)
	// fmt.Print("[")
	// for i := 0; i < j; i++{
	// 	if i != j-1{
	// 		fmt.Printf("\"%s\", ", kata[i])
	// 	}else{
	// 		fmt.Printf("\"%s\"]", kata[i])
	// 	}

	// }
}