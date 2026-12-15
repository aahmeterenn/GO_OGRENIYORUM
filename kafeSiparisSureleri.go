package main

import ("fmt"
		 "time"
		)

type Siparis struct{
	Ad string
	Sure int 
}

func siparisHazirla(s Siparis, kanal chan string){

time.Sleep(time.Duration(s.Sure)* time.Second)

mesaj := fmt.Sprintf("%s hazırlandı (%d sn)", s.Ad, s.Sure)
kanal <- mesaj
}

func main(){
baslangic := time.Now()

siparisler := []Siparis{
	{Ad: "Cay", Sure: 1},
	{Ad: "Tost", Sure:3},
	{Ad: "Tatlı", Sure:2},
}
sonucKanali := make(chan string)

for _, siparis:= range siparisler{
	go siparisHazirla(siparis,sonucKanali)
}

	for range len(siparisler){
		sonuc := <-sonucKanali
		fmt.Println(sonuc)
	}

	gecenSure :=  time.Since(baslangic).Seconds()
	fmt.Printf("Gecen süre: %.2f saniye\n", gecenSure)
 }  