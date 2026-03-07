package main

import "testing"

// TestCuadradoCalcularArea valida únicamente el método CalcularArea
// de la estructura Cuadrado, usando diferentes casos de prueba.
//
// La idea es que cualquier desarrollador o estudiante de ENCOM S.A.
// pueda leer los mensajes de error y entender rápidamente qué caso
// falló y por qué.
func TestCuadradoCalcularArea(t *testing.T) {
	type casoPrueba struct {
		nombreDelCaso       string
		longitudDelLado     float64
		areaEsperada        float64
	}

	casosDePrueba := []casoPrueba{
		{
			nombreDelCaso:   "lado entero pequeño",
			longitudDelLado: 2.0,
			areaEsperada:    4.0, // 2 * 2
		},
		{
			nombreDelCaso:   "lado entero mediano",
			longitudDelLado: 5.0,
			areaEsperada:    25.0, // 5 * 5
		},
		{
			nombreDelCaso:   "lado con decimales",
			longitudDelLado: 2.5,
			areaEsperada:    6.25, // 2.5 * 2.5
		},
		{
			nombreDelCaso:   "lado igual a cero",
			longitudDelLado: 0.0,
			areaEsperada:    0.0,
		},
	}

	const tolerancia = 0.000001

	for _, caso := range casosDePrueba {
		t.Run(caso.nombreDelCaso, func(t *testing.T) {
			// Creamos un nuevo cuadrado con la longitud indicada.
			cuadradoDePrueba := NuevoCuadrado(caso.longitudDelLado)

			// Calculamos el área usando el método CalcularArea.
			areaObtenida := cuadradoDePrueba.CalcularArea()

			// Calculamos la diferencia absoluta entre el valor esperado y el obtenido.
			diferencia := areaObtenida - caso.areaEsperada
			if diferencia < 0 {
				diferencia = -diferencia
			}

			// Si la diferencia es mayor que la tolerancia permitida,
			// consideramos que la prueba ha fallado.
			if diferencia > tolerancia {
				t.Errorf(
					"falló el cálculo del área en el caso %q: se esperaba un área de %.6f pero se obtuvo %.6f (longitudDelLado=%.6f)",
					caso.nombreDelCaso,
					caso.areaEsperada,
					areaObtenida,
					caso.longitudDelLado,
				)
			}
		})
	}
}

