package main

import (
	"fmt"
	"os"
	"time"
)

// CalcularPerimetro devuelve el perímetro del cuadrado usando la ecuación:
//
//   P = 4 * l
//
// donde:
//   - P es el perímetro del cuadrado,
//   - l es la longitud de uno de sus lados.
//
// En palabras sencillas, sumamos los cuatro lados del cuadrado.
func (c Cuadrado) CalcularPerimetro() float64 {
	// Aquí multiplicamos la longitud del lado por 4, porque
	// un cuadrado tiene exactamente cuatro lados iguales.
	return 4 * c.longitudLado
}

// main es un ejemplo sencillo de uso de la estructura Cuadrado.
//
// La idea es que un estudiante pueda ejecutar este programa
// y ver en pantalla tanto el área como el perímetro del cuadrado,
// acompañados de una breve explicación.
func main() {
	// Creamos un nuevo cuadrado indicando la longitud de su lado.
	// En este ejemplo, el lado mide 5 unidades (pueden ser centímetros, metros, etc.).
	longitudDelLado := 5.0
	cuadradoEjemplo := NuevoCuadrado(longitudDelLado)

	// Calculamos el área usando el método CalcularArea.
	areaDelCuadrado := cuadradoEjemplo.CalcularArea()

	// Calculamos el perímetro usando el método CalcularPerimetro.
	perimetroDelCuadrado := cuadradoEjemplo.CalcularPerimetro()

	// #region agent log
	// Instrumentación de depuración: registramos los valores calculados
	// para poder analizarlos luego en el archivo debug-f82c42.log.
	if archivoLog, err := os.OpenFile("debug-f82c42.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
		marcasTiempoMilisegundos := time.Now().UnixNano() / int64(time.Millisecond)
		fmt.Fprintf(
			archivoLog,
			"{\"sessionId\":\"f82c42\",\"runId\":\"run1\",\"hypothesisId\":\"H1\",\"location\":\"geometria.go:main\",\"message\":\"valores calculados en main\",\"data\":{\"longitudDelLado\":%f,\"areaDelCuadrado\":%f,\"perimetroDelCuadrado\":%f},\"timestamp\":%d}\n",
			longitudDelLado,
			areaDelCuadrado,
			perimetroDelCuadrado,
			marcasTiempoMilisegundos,
		)
		archivoLog.Close()
	}
	// #endregion

	// Mostramos resultados en consola con una explicación sencilla.
	fmt.Println("Ejemplo de cuadrado con lado =", longitudDelLado)
	fmt.Println("Área del cuadrado (lado x lado):", areaDelCuadrado)
	fmt.Println("Perímetro del cuadrado (4 x lado):", perimetroDelCuadrado)
}


