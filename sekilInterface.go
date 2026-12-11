package main

import ("fmt"
		"math"
	)
	type Sekil interface{
		Alan() float64
		Cevre() float64
		}

	type Diktörtgen struct{
		Genislik float64
		Yukseklik float64
	}

	type Daire struct{
		Yaricap float64
	}

	func (d Diktörtgen) Alan()float64{ //a alan
		return  d.Genislik * d.Yukseklik
	}

	func (d Diktörtgen) Cevre() float64{
		return  d.Genislik*2+d.Yukseklik*2
	}

	func (da Daire) Alan() float64{
		return  da.Yaricap*da.Yaricap * math.Pi
	}

	func (da Daire) Cevre()float64{
		return da.Yaricap*2*math.Pi
	}

	func sekilBilgisiYazdir(s Sekil){
		fmt.Printf("Alan: %.2f\nCevre: %.2f\n",s.Alan(),s.Cevre())

	}

	func main(){
		sekiller := []Sekil{
			Diktörtgen{Genislik: 10, Yukseklik: 5}, 
			Daire{Yaricap: 3},
		} 

		for _, sekil := range sekiller{
			sekilBilgisiYazdir(sekil)
		}
	}
	