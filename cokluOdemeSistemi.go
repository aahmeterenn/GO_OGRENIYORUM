package main

import (
	"fmt"
)

type OdemeYontemi interface {
	KomisyonHesapla(tutar float64) float64
	Ode(toplamTutar float64)
}

type KrediKarti struct{
	KartSahibi string
}

type Havale struct{
	Banka string
}

type Nakit struct{
	ParaBirimi string
}

func (k KrediKarti)KomisyonHesapla(tutar float64) float64{ // kredi kartı struct
	return tutar * 0.02 
}	

func (k KrediKarti)Ode(toplamTutar float64){ // kredi kartı struct
	fmt.Printf("Kart sahibi: %s\nÖdenen toplam tutar: %.2f ",k.KartSahibi, toplamTutar)
}

func (h Havale)KomisyonHesapla(tutar float64)float64{ //havale struct
	return 10
}

func (h Havale)Ode(toplamTutar float64){//havale struct
	fmt.Printf("Banka adı: %s\nÖdenen toplam tutar: %.2fTL\n", h.Banka,toplamTutar)
}

func (n Nakit)KomisyonHesapla(toplamTutar float64)float64{
	return 0
}

func(n Nakit)Ode(toplamTutar float64){
	fmt.Printf("Nakit (%s) ödenen toplam tutar: %.2f %s\n", n.ParaBirimi, toplamTutar, n.ParaBirimi)
}

func odemeYap(o OdemeYontemi,tutar float64){
	komisyon := o.KomisyonHesapla(tutar)
	toplam := tutar + komisyon
	o.Ode(toplam)
	fmt.Printf("Komisyon: %.2f TL\n---\n", komisyon)
}

func main(){
	islemler := []OdemeYontemi{
			KrediKarti{KartSahibi: "Ali"},
			Havale{Banka: "Ziraat"},
			Nakit{ParaBirimi: "TL"},
}

for _, yontem := range islemler{
	odemeYap(yontem,1000)
}
}