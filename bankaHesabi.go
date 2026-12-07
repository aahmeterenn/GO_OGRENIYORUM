package main

import ("fmt" 
		"errors"
	)

type BankaHesabi struct{
	Sahip string
	Bakiye float64
}

func (b *BankaHesabi) paraYatir(tutar float64) (float64, error) {
	if tutar<=0{
		return 0,errors.New("gecersiz tutar")
	}else{
		b.Bakiye += tutar
		return b.Bakiye, nil
	}
}

func (b *BankaHesabi) paraCek(tutar float64) (float64, error){
	if (tutar <= 0) {
		return 0, errors.New("geçersiz tutar")
	}
	if (tutar > b.Bakiye){
		return 0,errors.New("hesabınızda yeterli bakiye yok")
	}else{
		b.Bakiye -= tutar
		return b.Bakiye, nil
	}
}

func (b BankaHesabi) bilgiGoster(){
	fmt.Printf("Hesap sahibi: %s\nBakiye: %.1f", b.Sahip,b.Bakiye)
}

func main(){
	h:= BankaHesabi{Sahip: "Ali", Bakiye: 1000}
	sonuc,err := h.paraCek(100)
	if err != nil{
		fmt.Println("Hata: ",err)
	}
	fmt.Println(sonuc)

	sonuc2, err:= h.paraYatir(200)
	if err != nil{
		fmt.Println("Hata: ",err)
	}
	fmt.Println(sonuc2)
	h.bilgiGoster()
}

