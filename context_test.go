package golangcontext

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

// Pengenalan Context
// ● Context merupakan sebuah data yang membawa value, sinyal cancel, sinyal timeout dan sinyal deadline
// ● Context biasanya dibuat per request (misal setiap ada request masuk ke server web melalui http request)
// ● Context digunakan untuk mempermudah kita meneruskan value, dan sinyal antar proses, maksudnya kan kita sudah tau ya kalo menggunakan golang nanti akan banyak banget menggunakan goroutine, kadang butuh mengirim data-data secara konsisten, kita bisa sebenarnya bikin paramter, cuma kalo bikin parameter itu datanya harus kita passing terus, kadang kdang kita butuh kalo ada satu proses di batalkan semua proses ikutan dibatalkan, dengan menggunakan context hal ini bisa dilakukan. kalo sebelumnya kan kalo misal goroutine nya udh jalan sendiri udh kita ga bisa apaapain tuh goroutine nya jalan aja terus senduri, tapi dengan menggunakan context ada yg namanya sinyal cancel ini nantu bisa meng cancel context nya nanti goroutine nya ngerti ternyarta ada sinyal cancel dari context dan goroutine nya akan berhenti.

// Kenapa Context Perlu Dipelajari?
// ● Context di Golang biasa digunakan untuk mengirim data request atau sinyal ke proses lain. Jadi untuk meneruskan dari 1 proses ke proses yang lain itu bisa menggunakan context
// ● Dengan menggunakan context, ketika kita ingin membatalkan semua proses, kita cukup mengirim sinyal ke context, maka secara otomatis semua proses akan dibatalkan
// ● Hampir semua bagian di Golang memanfaatkan context, seperti database, http server, http client, dan lain-lain
// ● Bahkan di Google sendiri, ketika menggunakan Golang, context wajib digunakan dan selalu dikirim ke setiap function yang dikirim

// Package Context
// ● Context direpresentasikan di dalam sebuah interface Context
// ● interface Context terdapat dalam package context

// Membuat Context
// ● Karena Context adalah sebuah interface, untuk membuat context kita butuh sebuah struct yang sesuai dengan kontrak interface Context
// ● Namun kita tidak perlu membuatnya secara manual
// ● Di Golang package context terdapat function yang bisa kita gunakan untuk membuat Context. Jadi struct untuk context nya sudah ada tidak perlu lagi membuat secara manual

// Function Membuat Context
// 1. context.Background(): Membuat context kosong. Tidak pernah dibatalkan, tidak pernah timeout, dan tidak memiliki value apapun. Biasanya digunakan di main function atau dalam test, atau dalam awal proses request terjadi.

// 2. context.TODO(): Membuat context kosong seperti Background(), namun biasanya menggunakan ini ketika belum jelas context apa yang ingin digunakan

func TestContext(t *testing.T) {
	// cara membuat context baik dengan background dan todo
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}

// Parent dan Child Context
// ● Context menganut konsep parent dan child jadi semacam pewarisan
// ● Artinya, saat kita membuat context, kita bisa membuat child context dari context yang sudah ada
// ● Parent context bisa memiliki banyak child, namun child hanya bisa memiliki satu parent context
// ● Konsep ini mirip dengan pewarisan di pemrograman berorientasi object

// Hubungan Antara Parent dan Child Context
// ● Parent dan Child context akan selalu terhubung dan tidak bisa dilepas
// ● Saat nanti kita melakukan misal pembatalan context A, maka semua child dan sub child dari context A akan ikut dibatalkan
// ● Namun jika misal kita membatalkan context B, hanya context B dan semua child dan sub child nya yang dibatalkan, parent context B tidak akan ikut dibatalkan
// ● Begitu juga nanti saat kita menyisipkan data ke dalam context A, semua child dan sub child nya bisa mendapatkan data tersebut
// ● Namun jika kita menyisipkan data di context B, hanya context B dan semua child dan sub child nya yang mendapat data, parent context B tidak akan mendapat data

// Immutable
// ● Context merupakan object yang Immutable, artinya setelah Context dibuat, dia tidak bisa diubahlagi
// ● Ketika kita menambahkan value ke dalam context, atau menambahkan pengaturan timeout dan yang lainnya, secara otomatis akan membentuk child context baru, bukan merubah context tersebut

// Context With Value
// ● Pada saat awal membuat context, context tidak memiliki value yang kita buat dengan background atau todo itu tidak ada datanya
// ● Kita bisa menambah sebuah value dengan data Pair (key - value) ke dalam context
// ● Saat kita menambah value ke context, secara otomatis akan tercipta child context baru (baca ulang Immutable), artinya original context nya tidak akan berubah sama sekali
// ● Untuk membuat menambahkan value ke context, kita bisa menggunakan function context.WithValue(parent, key, value)

func TestContextWithValue(t *testing.T) {
	contextA := context.Background()

	// ini anaknya context A
	contextB := context.WithValue(contextA, "b", "B")
	contextC := context.WithValue(contextA, "c", "C")

	// ini anaknya context B
	contextD := context.WithValue(contextB, "d", "D")
	contextE := context.WithValue(contextB, "e", "E")

	// ini anaknya context C
	contextF := context.WithValue(contextC, "f", "F")
	contextG := context.WithValue(contextF, "g", "G")

	fmt.Println(contextA)
	fmt.Println(contextB)
	fmt.Println(contextC)
	fmt.Println(contextD)
	fmt.Println(contextE)
	fmt.Println(contextF)
	fmt.Println(contextG)

	fmt.Println(contextF.Value("f")) // ada
	fmt.Println(contextF.Value("c")) // ada tapi punya parent karena c itu parent f
	fmt.Println(contextF.Value("b")) // ga ada karena b bukan parent f
	fmt.Println(contextA.Value("b")) // tidak bisa ngambil data dari child, kalo di balik jadi tidak error tapi misal contextB.Value("a")
}

// Context With Cancel
// ● Selain menambahkan value ke context, kita juga bisa menambahkan sinyal cancel ke context
// ● Kapan sinyal cancel diperlukan dalam context?
// ● Biasanya ketika kita butuh menjalankan proses lain (misal goroutine), dan kita ingin bisa memberi sinyal cancel ke proses tersebut
// ● Biasanya proses ini berupa goroutine yang berbeda, sehingga dengan mudah jika kita ingin membatalkan eksekusi goroutine, kita bisa mengirim sinyal cancel ke context nya. nanti tinggal goroutine nya yg mendeteksi kalo ada sinyal cancel dia akan membatalkan proses selanjutnya
// ● Namun ingat, goroutine yang menggunakan context, tetap harus melakukan pengecekan terhadap context nya, jika tidak, tidak ada gunanya. contoh kita bikin parameter context tapi tidak pernah di pake di goroutine nya, sama aja bohong ga kepake juga, goroutine nya tidak akan pernah dibatalkan.
// ● Untuk membuat context dengan cancel signal, kita bisa menggunakan function context.WithCancel(parent). ini akan menjadi child context baru lagi, bukan berarti mengubah si parent nya tapi akan menciptakan context child baru

// biar kebayang apa gunanya kita perlu membuat signal cancel ini di dalam sebuah context, kita akan mebuat simulasi dulu, membuat sebuah goroutine yang kelihatanya tidak ada masalah, tapi sebenarnya dia istilah yg bernama goroutine lick. goroutine lick adalah goroutine yg jalan terus tidak pernah berhenti. dan kita tidak bisa menghentikan goroutine tersebut.

// Ini versi salah karena goroutine lick yg disebabkan loop tanpa henti
// func CreateCounter() chan int {
// 	// membuat channel dengan tipe ineger
// 	destination := make(chan int)

// 	// menjalakan goroutine
// 	go func() {
// 		// jangan lupa close channel nya atau bakal kenal memory leak (channel nya akan menggantung terus di memory jika tidak di close, direkomendasikan close channel) sengaja ku aing dikasih defer biar close selalu dilakukan di akhir function
// 		defer close(destination)

// 		counter := 1
// 		// perulangan tanpa henti karena tidak make kondisi
// 		for {
// 			// mengisi data ke channel
// 			destination <- counter
// 			// increment
// 			counter++
// 		}
// 	}()
// 	// balikan si channel na
// 	return destination
// }

// func TestContextWithCancel(t *testing.T) {
// 	// Cek goroutine sebelum
// 	fmt.Println("Total Goroutine", runtime.NumGoroutine())

// 	destination := CreateCounter()
// 	// ini menggunakan range channel namanya untuk penjelasan nya baca ulang range channel di go goroutine
// 	for n := range destination {
// 		fmt.Println("Counter", n)
// 		if n == 10 {
// 			break
// 		}
// 	}

// 	// Cek goroutine setelah
// 	fmt.Println("Total goroutine", runtime.NumGoroutine())
// }

// Ini versi benar
func CreateCounter(ctx context.Context) chan int {
	// membuat channel dengan tipe ineger
	destination := make(chan int)

	// menjalakan goroutine
	go func() {
		// jangan lupa close channel nya atau bakal kenal memory leak (channel nya akan menggantung terus di memory jika tidak di close, direkomendasikan close channel) sengaja ku aing dikasih defer biar close selalu dilakukan di akhir function
		defer close(destination)

		counter := 1
		// perulangan tanpa henti karena tidak make kondisi
		for {
			// untuk mengsolved kan masalah loop tanpa henti ini bisa menggunakan yg namanya default select. kalo lupa lagi tentang default select baca lagi materinya di go gorountine
			select {
			case <-ctx.Done():
				return
			default:
				// mengisi data ke channel
				destination <- counter
				counter++

				// simulasi slow proses jadi ini digunakan ketika sedang run unit test context with timeout jika run context cancel matika saja
				time.Sleep(1 * time.Second)
			}
		}
	}()
	// balikan si channel na
	return destination
}

func TestContextWithCancel(t *testing.T) {
	// Cek goroutine sebelum
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	parentContext := context.Background()
	ctx, cancel := context.WithCancel(parentContext)

	destination := CreateCounter(ctx)
	// ini menggunakan range channel namanya untuk penjelasan nya baca ulang range channel di go goroutine
	for n := range destination {
		fmt.Println("Counter", n)
		if n == 10 {
			break
		}
	}

	// mengirim sinyal cancel ke context
	cancel()

	// besok revisi jangan gunakan sleep, tapi gunakan waitgroup sekarang udh ngantuk
	time.Sleep(2 * time.Second)

	// Cek goroutine setelah
	fmt.Println("Total goroutine", runtime.NumGoroutine())
}

// Context With Timeout
// ● Selain menambahkan value ke context, dan juga sinyal cancel, kita juga bisa menambahkan sinyal cancel ke context secara otomatis dengan menggunakan pengaturan timeout. Kalo sebelumnya menggunakan cancel balikan nya cancel function, cancel function kan perlu di eksekusi secara manual dan baru gorountine otomatis dibatalkan
// ● Dengan menggunakan pengaturan timeout, kita tidak perlu melakukan eksekusi cancel secara manual, cancel akan otomatis di eksekusi jika waktu .timeout sudah terlewati
// ● Penggunaan context dengan timeout sangat cocok ketika misal kita melakukan query ke database atau http api, namun ingin menentukan batas maksimal timeout nya
// ● Untuk membuat context dengan cancel signal secara otomatis menggunakan timeout, kita bisa menggunakan function context.WithTimeout(parent, duration)

func TestContextWithTimeOut(t *testing.T) {
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	parentContext := context.Background()
	// setelah 5 detik context nya selesai
	ctx, cancel := context.WithTimeout(parentContext, 5*time.Second)

	defer cancel()

	destination := CreateCounter(ctx)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())
	for n := range destination {
		fmt.Println("Counter", n)
	}

	// sengaja make timer  untuk memastikan goroutine nya mati, karena jika tidak menggunakan timer keburu eksekusi println nya duluan karen goroutine menggunakan async (paralel)
	time.Sleep(3 * time.Second)

	fmt.Println("Total goroutine", runtime.NumGoroutine())
}

// Context With Deadline
// ● Selain menggunakan timeout untuk melakukan cancel secara otomatis, kita juga bisa menggunakan deadline
// ● Pengaturan deadline sedikit berbeda dengan timeout, jika timeout kita beri waktu dari sekarang, kalo deadline ditentukan kapan waktu timeout nya, misal jam 12 siang hari ini
// ● Untuk membuat context dengan cancel signal secara otomatis menggunakan deadline, kita bisa menggunakan function context.WithDeadline(parent, time)

func TestContextWithDeadLine(t *testing.T) {
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	parent := context.Background()
	// context akann selesai sesuai custom deadline
	ctx, cancel := context.WithDeadline(parent,
		// ini kasih deadline nya 5 detik saja
		time.Now().Add(5*time.Second),
		// jika ingin custom waktu deadline
		// time.Date(
		// 	2025, 12, 31, // Tahun, Bulan, Tanggal
		// 	23, 59, 59, // Jam, Menit, Detik
		// 	0,          // Nanoseconds
		// 	time.Local, // Timezone (bisa pakai time.Local jika mau WIB)
		// ),
	)

	defer cancel()

	destination := CreateCounter(ctx)
	fmt.Println("Total Goroutine", runtime.NumGoroutine())
	for n := range destination {
		fmt.Println("Counter", n)
	}

	// sengaja make timer  untuk memastikan goroutine nya mati, karena jika tidak menggunakan timer keburu eksekusi println nya duluan karen goroutine menggunakan async (paralel)
	time.Sleep(3 * time.Second)

	fmt.Println("Total goroutine", runtime.NumGoroutine())
}
