package main

import "fmt"
import "time"

type datHD struct {
	NamaHD string
	ID string
	pass string
}
type helpdesk [4] datHD
var hd helpdesk

type ident struct {
	nama string
	nim string
}
var identitas [4] ident

type DtAngKmr struct {
	identitas [4] ident
	no string
	kunci string
}
type NoKamar [4][2] DtAngKmr
var nKmr NoKamar

type datpen struct {
	ID string
	kmr string
	tgl string
	jam string
	lt int
	nom int
}
type penitipan [8] datpen
var dep penitipan

func main () {
	var i, j, k int
	var menu, tgl, noId, nomhs,kamar, katakunci, menuH string
	var terisi, out bool
	out = false
	for !out {
		fmt.Println("Isi data Helpdesk : ")
		i = 0
		for i < 4 {
			fmt.Scanln(&hd[i].NamaHD, &hd[i].ID, &hd[i].pass)
			i = i + 1
		}
		fmt.Println("Isi data anggota Kamar : ")
		i = 0
		for i < 4 {
			j = 0
			for j < 2 {
				fmt.Scan(&nKmr[i][j].no, &nKmr[i][j].kunci)
				k = 0
				for k < 4 {
					fmt.Scanln(&nKmr[i][j].identitas[k].nama, &nKmr[i][j].identitas[k].nim)
					k = k + 1
				}
				j = j + 1
			}
			i = i + 1
		}
		for menuH != "4" {
			menu_helpdesk ()
			fmt.Print("Silakan pilih menu : ")
			fmt.Scan(&menuH)
			switch menuH {
			case "1" : 
				noId = masuk(hd)
				hdBertugas(&dep, noId)
				fmt.Print("Masukkan Tanggal : ")
				fmt.Scan(&tgl)
				menu = ""
				for menu != "4" {
					menuu()
					fmt.Print("Silakan pilih menu : ")
					fmt.Scan(&menu)
					switch menu  {
					case "1" : 
						fmt.Print("Masukkan NIM Anda : ")
						fmt.Scan(&nomhs)
						cari_Kamar(nomhs, &nKmr, &i, &j, &kamar)
						edit_penitipan(&dep, kamar, i, j, &nKmr, tgl, noId)
					case "2" :
						cek_Kamar(nKmr, &i, &j, &terisi)
						ambil_kunci (&dep,&nKmr,i,j,terisi)
					case "3" :
						noId = masuk (hd)
						hdBertugas (&dep, noId)
						menu = "4"
					}
				}
			case "2" :
				masihAdaKunci(&dep)
				fmt.Println("")
				fmt.Println("------------------------------------------------------------------------------------------------")
				fmt.Println("")
			case "3" :
				fmt.Print("Masukkan Password : ")
				fmt.Scan(&katakunci)
				o := 1
				for o < 3 {
					if katakunci == "abc123" {
						out = true
						o = 3
						menuH = "4"
					} else {
						fmt.Print("Password salah, Masukkan ulang Password : ")
						fmt.Scan(&katakunci)
						o = o + 1
						if katakunci == "abc123" {
							out = true
							o = 3
							menuH = "4"
						}
					}
				}
				if !out {
					menuH ="0"
				}
			}
		
		}
	}
}

func menu_helpdesk () {
	fmt.Println("========================")
	fmt.Println(" Menu :                 ")
	fmt.Println(" 1. Masuk/Ganti Shift   ")
	fmt.Println(" 2. Pulang              ")
	fmt.Println(" 3. Out                 ")
	fmt.Println("========================")

}
func menuu () {
	fmt.Println(" ______________________")
	fmt.Println("|Menu :                |")
	fmt.Println("|1. Penitipan Kunci    |")
	fmt.Println("|2. Pengambilan Kunci  |")
	fmt.Println("|3. Menu Helpdesk      |")
	fmt.Println("|______________________|")
}

func masuk(hd helpdesk) string {
	var i int
	var password, noId string
	var sesuai bool
	
	sesuai = false
	fmt.Print("Masukkan Nomor ID Anda : ")
	fmt.Scan(&noId)
	for !sesuai {
		i = 0
		for i < 4 && !sesuai {
			if hd[i].ID == noId {
				sesuai = true
				fmt.Print("Masukkan Passsword : ")
				fmt.Scan(&password)
				for hd[i].pass != password {
					fmt.Print("Password tidak sesuai, silakan masukkan ulang : ")
					fmt.Scan(&password)
				}
			}
			i = i + 1
		}
		if !sesuai {
			fmt.Print("ID Tidak ditemukan, silakan masukkan ulang ID Anda : ")
			fmt.Scan(&noId)
		}
	}
	return noId
}

func hdBertugas (dep *penitipan, noId string) {
	var m int
	m = 0
	for m < 8 {
		if dep[m].kmr != "" {
			dep[m].ID = noId
		}
		m = m + 1
	}
}

func cari_Kamar (nomhs string, nKmr *NoKamar, i, j *int, kamar *string) {
	var k, l, m int
	var sesuai, ketemu bool
	sesuai = false
	ketemu = false
	for !sesuai {
		l = 0
		for l < 4 && !ketemu {
			m = 0
			for m < 2 && !ketemu {
				k = 0
				for k < 4 && !ketemu {
					if nomhs == nKmr[l][m].identitas[k].nim {
						ketemu = true
						sesuai = true
						*i = l
						*j = m
						*kamar = nKmr[l][m].no
					}
					k = k + 1
				}
				m = m + 1
			}
			l = l + 1
		}
		if !sesuai {
			fmt.Println("NIM tidak sesuai")
			fmt.Print("Masukkan NIM Anda : ")
			fmt.Scan(&nomhs)
		}
	}

}


func edit_penitipan(dep *penitipan,kamar string, i,j int, nKmr *NoKamar, tgl, noId string) {
	var n int
	var kosong bool
	n = 0
	kosong = false
	for n < 8 && !kosong {
		if dep[n].kmr == "" {
			kosong = true
		}
		n = n + 1
	}
	if nKmr[i][j].kunci == "1" {
		n = n - 1
		dep[n].kmr = kamar
		dep[n].tgl = tgl
		dep[n].lt = i
		dep[n].nom = j
		nKmr[i][j].kunci = "0"
		dep[n].ID = noId
		t := time.Now()
		dep[n].jam = t.Format(time.Kitchen)
		fmt.Println("Kunci kamar nomor ",dep[n].kmr," telah dititipkan kepada hd dengan nomor ID ",dep[n].ID," pada jam ",dep[n].jam)
	}
}

func cek_Kamar (nKmr NoKamar, i *int, j *int, terisi *bool) {
	var k, l, m int
	var sesuai bool
	var nomhs string
	m = 1
	sesuai = false
	*terisi = false
	fmt.Print("Masukkan NIM Anda : ")
	fmt.Scan(&nomhs)
	for !sesuai {
		m = 0
		for m < 4 {
			l = 0
			for l < 2 && !sesuai {
				k = 0
				for k < 4 && !sesuai  {
					if nomhs == nKmr[m][l].identitas[k].nim {
						sesuai = true
							*i = m
							*j = l
						if nKmr[m][l].kunci != "1" {
							*terisi = true
						}
					}
					k = k + 1
				}
				l = l + 1
			}
			m = m + 1
		}	
		if !sesuai {
			fmt.Print("NIM tidak sesuai, silakan masukkan ulang : ")
			fmt.Scan(&nomhs)
		}
	}
}

func ambil_kunci (dep *penitipan,nKmr *NoKamar, i, j int, terisi bool) {
	var h, k int
	var found bool
	var temp datpen
	
	if !terisi {
		fmt.Println("Kunci kamar nomor ", nKmr[i][j].no, "tidak sedang dititipkan") 
	} else {
		found = false
		h = 0
		for h < 8 && !found {
			if nKmr[i][j].no == dep[h].kmr {
				found = true
				dep[h].kmr =""
				dep[h].tgl =""
				dep[h].jam =""
			}
			h = h + 1
		} 
		if found {
			nKmr[i][j].kunci = "1"
			fmt.Println("Silahkan mengambil kunci kamar nomor", nKmr[i][j].no)
			for dep[h].kmr != "" {
				k = h - 1
				temp = dep[k]
				dep[k] = dep[h]
				dep[h] = temp
				h = h + 1
			}
		}
	}
}

func masihAdaKunci (dep *penitipan) {
	var s, i, t, e, min int
	var temp datpen
	
	t = -1
	i = 0
	for i < 8 {
		if dep[i].kmr != "" {
			t = t + 1
		}
		i++
	}
	s = 0
	e = t
	for  s < e {
		min = s
		i = s + 1
		for i <= e {
			if dep[i].kmr < dep[min].kmr {
				min = i
			}
			i++
		}
		temp = dep[min]
		dep[min] = dep[s]
		dep[s] = temp
		s++
	}
	i = 0
	for i < 8 {
		if dep[i].kmr != "" {
			fmt.Println(dep[i].kmr)
			dep[i].kmr = ""
			dep[i].tgl = ""
			dep[i].jam = ""
			nKmr[dep[i].lt][dep[i].nom].kunci = "1"
		}
		i++
	}
}