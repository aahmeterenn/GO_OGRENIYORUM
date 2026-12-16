package main

import ("fmt"
		"sync"
		"time")

		type Dosya struct{
			Ad string
			Sure int 
		}

		func dosyaİndir(d Dosya, kanal chan string, wg *sync.WaitGroup){
			defer wg.Done() // fonksiyondan çıkış
			kanal<- fmt.Sprintf("%s indirmesi başladı...\n", d.Ad)
			time.Sleep(time.Duration(d.Sure)*time.Second)
			kanal<- fmt.Sprintf("%s indirildi (%d sn)\n", d.Ad, d.Sure)
			
		}
		
		
		func main(){
			baslangic :=  time.Now()
			sonucKanali := make(chan string) 
			var wg sync.WaitGroup
			dosyalar := []Dosya{
				{"pdf", 5},
				{"jpeg",3},
				{"png",1},
			}

			for _, d := range dosyalar{
				wg.Add(1)
				go dosyaİndir(d, sonucKanali, &wg)
			}

			go func() {
				wg.Wait()
				close(sonucKanali)
			}()

			for mesaj := range sonucKanali{
				fmt.Printf(mesaj)
			}
		fmt.Printf("%.2f saniye",time.Since(baslangic).Seconds())	
		}
