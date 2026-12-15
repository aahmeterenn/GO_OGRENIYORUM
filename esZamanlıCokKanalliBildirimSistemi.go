package main

import ("fmt"
		"time")

type Bildirimci interface{
	Gonder(mesaj string) string
}

type Email struct {
	Adres string
	Gecikme int 
}

type SMS struct{
	Telefon string 
	Gecikme int 
}

type PushBildirim struct{
	CihazID string 
	Gecikme int 
}

func arkaPlandaGonder(b Bildirimci, mesaj string, kanal chan string){
	sonuc := b.Gonder(mesaj)
	kanal <- sonuc
}

func (e Email) Gonder(mesaj string) string{
	time.Sleep(time.Duration(e.Gecikme)*time.Second)
	return fmt.Sprintf("Email (%s) -> '%s' gönderildi (%d sn)", e.Adres, mesaj, e.Gecikme)
}

func (s SMS) Gonder(mesaj string) string{
	time.Sleep(time.Duration(s.Gecikme)*time.Second)
	return fmt.Sprintf("SMS (%s) -> '%s' gönderildi (%d sn)", s.Telefon, mesaj, s.Gecikme)
}

func (p PushBildirim) Gonder(mesaj string) string{
	time.Sleep(time.Duration(p.Gecikme)*time.Second)
	return fmt.Sprintf("Email (%s) -> '%s' gönderildi (%d sn)", p.CihazID, mesaj, p.Gecikme)
}

func main(){
	baslangic := time.Now()
	sonucKanali := make(chan string)

	bildirimler := []Bildirimci{
		Email{Adres: "ali@ornek.com", Gecikme: 2},
		SMS{Telefon: "05551234567", Gecikme:1},
		PushBildirim{CihazID: "İphone-15", Gecikme: 3},
	}

	for _, alici := range bildirimler{
		go arkaPlandaGonder(alici, "Kargonuz yola çıktı!", sonucKanali)
	}

	for range bildirimler{
	fmt.Println(<-sonucKanali)
}
fmt.Printf("Toplam süre: %.2f saniye\n",time.Since(baslangic).Seconds())
}
