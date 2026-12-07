package main

import "fmt"

func main(){

	diller := []string{"go","python","c","c++","java"}
	isimAdetler := map[string]int{}

	for _, dil:= range diller{
		isimAdetler[dil]++
	}

	for isim, adet:=range isimAdetler{
		fmt.Println(isim, ":", adet)
	}
}