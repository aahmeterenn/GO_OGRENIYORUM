package main

import "fmt"

type Diktörtgen struct{
		Genislik float64
		Yukseklik float64
	}

	func (d *Diktörtgen) Alan() float64{
		return d.Genislik*d.Yukseklik
		}
		
	func (d *Diktörtgen) Olceklendir(carpan float64){
		d.Genislik *= carpan
		d.Yukseklik *= carpan 	
	}

func main(){
	d := Diktörtgen{Genislik: 10, Yukseklik:5}
	fmt.Println(d.Alan())
	d.Olceklendir(2)
	fmt.Println(d.Genislik,d.Yukseklik,d.Alan())
}