package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const MAX = 5

type Queue struct {
	data  [MAX]string
	head  int
	tail  int
	count int
}

var antrian Queue

func initQueue() {
	fmt.Println("Program Antrian Lagu di Inisialisasi")
	antrian.head = 0
	antrian.tail = -1
	antrian.count = 0
}

func isEmpty() bool {
	return antrian.count == 0
}

func isFull() bool {
	return antrian.count == MAX
}

func enqueue(d string) {
	if !isFull() {
		antrian.tail = (antrian.tail + 1) % MAX
		antrian.data[antrian.tail] = d
		antrian.count++
		fmt.Printf("Masuk antrian baru pada posisi %d: \"%s\"\n", antrian.tail, d)
	} else {
		fmt.Printf("\"%s\" tidak bisa dimasukkan karena antrian penuh\n", d)
		fmt.Printf("\tJumlah antrian adalah %d\n", antrian.count)
	}
}

func dequeue() string {
	if !isEmpty() {
		c := antrian.data[antrian.head]
		antrian.head = (antrian.head + 1) % MAX
		antrian.count--
		fmt.Printf("Lagu \"%s\" keluar dari antrian\n", c)
		return c
	} else {
		fmt.Println("Antrian kosong, tidak ada yang bisa dikeluarkan")
		return ""
	}
}

func countElement() int {
	return antrian.count
}

func printPosition() {
	fmt.Printf("\tPosisi head : %d\ttail : %d\n\n", antrian.head, antrian.tail)
}

func printQueue() {
	if antrian.count > 0 {
		fmt.Printf("\tAntrian Lagu : ")
		for i := 0; i < antrian.count; i++ {
			fmt.Printf("\"%s\" | ", antrian.data[(antrian.head+i)%MAX])
		}
		fmt.Println()
	} else {
		fmt.Println("\tAntrian kosong")
	}
}

func main() {
	initQueue()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n╔════════════════════════════════════════╗")
		fmt.Println("║       PEMUTAR MUSIK - QUEUE            ║")
		fmt.Println("╠════════════════════════════════════════╣")
		fmt.Println("║  1. Tambah Lagu (Enqueue)              ║")
		fmt.Println("║  2. Putar Lagu (Dequeue)               ║")
		fmt.Println("║  3. Tampilkan Antrian                  ║")
		fmt.Println("║  4. Tampilkan Posisi Head & Tail       ║")
		fmt.Println("║  5. Tampilkan Jumlah Antrian           ║")
		fmt.Println("║  6. Keluar                             ║")
		fmt.Println("╚════════════════════════════════════════╝")
		fmt.Print("Pilih menu [1-6]: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Print("\nMasukkan judul lagu  : ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)
			if title == "" {
				fmt.Println("Judul lagu tidak boleh kosong.")
				continue
			}

			fmt.Print("Masukkan nama artis  : ")
			artist, _ := reader.ReadString('\n')
			artist = strings.TrimSpace(artist)
			if artist == "" {
				artist = "Unknown"
			}

			lagu := title + " - " + artist
			enqueue(lagu)
			printQueue()

		case "2":
			dequeue()
			printQueue()

		case "3":
			printQueue()
			printPosition()

		case "4":
			printPosition()

		case "5":
			fmt.Printf("\tJumlah antrian lagu: %d\n", countElement())

		case "6":
			fmt.Println("\nProgram selesai.")
			return

		default:
			fmt.Println("Pilihan tidak valid. Silakan masukkan angka 1-6.")
		}
	}
}
