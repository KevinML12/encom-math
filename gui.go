package main

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Este archivo define una interfaz gráfica muy sencilla usando Fyne.
//
// La idea es que cualquier estudiante, incluso con poco contacto previo
// con computadoras, pueda:
//   1. Escribir la medida del lado de un cuadrado.
//   2. Presionar un botón para calcular el área o el perímetro.
//   3. Leer una explicación clara del resultado.
func main() {
	aplicacion := app.New()

	ventana := aplicacion.NewWindow("Módulo de Geometría - ENCOM S.A.")
	ventana.Resize(fyne.NewSize(480, 320))

	// Campo donde el estudiante escribe la longitud del lado.
	campoLongitudLado := widget.NewEntry()
	campoLongitudLado.SetPlaceHolder("Escribe aquí la medida del lado (ejemplo: 3.5)")

	// Etiqueta grande para mostrar el resultado con una explicación sencilla.
	etiquetaResultado := widget.NewLabel("Ingresa la medida del lado y luego elige qué quieres calcular.")
	etiquetaResultado.Wrapping = fyne.TextWrapWord

	// Función auxiliar para convertir el texto del campo en un número.
	obtenerLongitudLado := func() (float64, error) {
		texto := strings.TrimSpace(campoLongitudLado.Text)
		if texto == "" {
			return 0, fmt.Errorf("no se ingresó ningún valor para el lado")
		}

		// Permitimos que el estudiante use coma o punto para los decimales.
		texto = strings.ReplaceAll(texto, ",", ".")

		valor, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			return 0, fmt.Errorf("el valor ingresado no es un número válido")
		}

		if valor < 0 {
			return 0, fmt.Errorf("la longitud del lado no puede ser negativa")
		}

		return valor, nil
	}

	// Botón para calcular el área usando el método CalcularArea.
	botonCalcularArea := widget.NewButton("Calcular Área", func() {
		longitudLado, err := obtenerLongitudLado()
		if err != nil {
			etiquetaResultado.SetText("Por favor, revisa el dato ingresado para el lado: " + err.Error())
			return
		}

		cuadrado := NuevoCuadrado(longitudLado)
		area := cuadrado.CalcularArea()

		mensaje := fmt.Sprintf(
			"Para un cuadrado con lado de %.2f unidades,\n"+
				"el área es de %.2f unidades cuadradas.\n\n"+
				"Recordá que usamos la fórmula: A = lado × lado.",
			longitudLado,
			area,
		)

		etiquetaResultado.SetText(mensaje)
	})

	// Botón para calcular el perímetro usando el método CalcularPerimetro.
	botonCalcularPerimetro := widget.NewButton("Calcular Perímetro", func() {
		longitudLado, err := obtenerLongitudLado()
		if err != nil {
			etiquetaResultado.SetText("Por favor, revisa el dato ingresado para el lado: " + err.Error())
			return
		}

		cuadrado := NuevoCuadrado(longitudLado)
		perimetro := cuadrado.CalcularPerimetro()

		mensaje := fmt.Sprintf(
			"Para un cuadrado con lado de %.2f unidades,\n"+
				"el perímetro es de %.2f unidades de longitud.\n\n"+
				"Recordá que usamos la fórmula: P = 4 × lado.",
			longitudLado,
			perimetro,
		)

		etiquetaResultado.SetText(mensaje)
	})

	contenedorBotones := container.NewHBox(
		botonCalcularArea,
		botonCalcularPerimetro,
	)

	contenido := container.NewVBox(
		widget.NewLabel("Lado del cuadrado:"),
		campoLongitudLado,
		contenedorBotones,
		etiquetaResultado,
	)

	ventana.SetContent(contenido)
	ventana.ShowAndRun()
}

