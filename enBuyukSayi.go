package	main

import (
		"errors" 
		"fmt"
	)

func enBuyukBul(sayilar []int) (int, error){
	if len(sayilar)==0{
		return 0,errors.New("liste boş olamaz")
	}else{
		enBuyuk:= sayilar[0]
	for _, sayi:= range sayilar{
		if enBuyuk<sayi {
			enBuyuk = sayi
		}
	}
	return enBuyuk, nil	
}
	

}

func main(){
	sayilar:=[]int{546090}
	sonuc,err:= enBuyukBul(sayilar)

	if err != nil{
		fmt.Println("Hata:",err)
		return 
	}

	fmt.Println("en buyuk sayı: ", sonuc)
}