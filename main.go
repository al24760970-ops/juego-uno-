package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

type Card struct {
	C string // Color
	V string // Valor
}

type Jugador struct {
	Nombre string
	Cartas []Card
}

type Partida struct {
	Mazo     []Card
	Jugs     []Jugador
	Descarte []Card
	Turno    int
}

func main() {
	juego := Partida{
		Jugs: []Jugador{{Nombre: "Hector"}, {Nombre: "Pakkoo"}},
	}

	// 1. Crear mazo
	colores := []string{"Rojo", "Verde", "Azul", "Amarillo"}
	nums := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	for _, c := range colores {
		for _, v := range nums {
			juego.Mazo = append(juego.Mazo, Card{c, v})
		}
	}
	rand.Shuffle(len(juego.Mazo), func(i, j int) {
		juego.Mazo[i], juego.Mazo[j] = juego.Mazo[j], juego.Mazo[i]
	})

	// 2. Repartir
	for i := 0; i < 5; i++ {
		for j := range juego.Jugs {
			juego.Jugs[j].Cartas = append(juego.Jugs[j].Cartas, juego.Mazo[len(juego.Mazo)-1])
			juego.Mazo = juego.Mazo[:len(juego.Mazo)-1]
		}
	}
	juego.Descarte = append(juego.Descarte, juego.Mazo[len(juego.Mazo)-1])
	juego.Mazo = juego.Mazo[:len(juego.Mazo)-1]

	// 3. Bucle principal
	lector := bufio.NewReader(os.Stdin)

	for {
		p := &juego.Jugs[juego.Turno]
		tope := juego.Descarte[len(juego.Descarte)-1]

		fmt.Println("\n============================")
		fmt.Println("Turno de:", p.Nombre)
		fmt.Println("Carta en mesa:", tope.C, tope.V)
		fmt.Println("Tus cartas:")
		for i, c := range p.Cartas {
			fmt.Printf("%d: %s %s | ", i, c.C, c.V)
		}

		var op int
		fmt.Print("\nElegir carta (o -1 para robar): ")
		fmt.Scan(&op)

		jugadaValida := false

		if op == -1 {
			// Robar carta
			if len(juego.Mazo) > 0 {
				carta := juego.Mazo[len(juego.Mazo)-1]
				juego.Mazo = juego.Mazo[:len(juego.Mazo)-1]
				p.Cartas = append(p.Cartas, carta)
				fmt.Println("Robaste una carta.")
				jugadaValida = true
			} else {
				fmt.Println("¡No quedan cartas en el mazo!")
			}
		} else if op >= 0 && op < len(p.Cartas) {
			c := p.Cartas[op]
			if c.C == tope.C || c.V == tope.V {
				juego.Descarte = append(juego.Descarte, c)
				p.Cartas = append(p.Cartas[:op], p.Cartas[op+1:]...)
				fmt.Println("¡Jugaste:", c.C, c.V, "!")
				jugadaValida = true
			} else {
				fmt.Println("¡Carta inválida! Debe coincidir color o valor.")
			}
		} else {
			fmt.Println("Opción no válida.")
		}

		// Verificación de victoria
		if len(p.Cartas) == 0 {
			fmt.Println("\n¡¡¡", p.Nombre, "ganó el juego!!!")
			break
		}

		// Solo pasamos el turno si la acción fue válida
		if jugadaValida {
			juego.Turno = (juego.Turno + 1) % len(juego.Jugs)
		}

		fmt.Println("\nPresiona Enter para el siguiente turno...")
		lector.ReadString('\n')
	}
}