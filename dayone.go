package main

import "fmt" // import format buat cetak tulisan

func main() {
    // String
    fmt.Println("Belajar Go day one")
    
    // Number -> integer
    fmt.Println("Satu: ", 1)
    fmt.Println("Dua: ", 2)
    fmt.Println("Tiga koma lima: ", 3.5)
    
    // boolean -> bool
    fmt.Println("Benar: ", true)
    fmt.Println("Salah: ", false)
    
    // string function
    fmt.Println(len("Hai aku belajar Golang")) // berapa jumlah karakter di string
    fmt.Println("Hai aku baru belajar Golang"[0]) // mengambil isi string dari index yang ditentukan
    // index awal dimulai dari index 0
    // isi string yang diambil akan menjadi byte
    
    // Variable
    
    var name = "Aku adven"
    fmt.Println(name)
    
    name = "Bernad Hama" 
    fmt.Println(name)
    
    jawa:= "Jawa Hama"
    fmt.Println(jawa)
    
}