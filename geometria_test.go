package main

import "testing"

// TestCalcularArea verifica que el método CalcularArea
// devuelva el valor correcto para diferentes longitudes de lado,
// incluyendo valores con decimales.
func TestCalcularArea(t *testing.T) {
	type casoPrueba struct {
		nombre        string
		longitudLado  float64
		areaEsperada  float64
	}

	casos := []casoPrueba{
		{
			nombre:       "lado entero pequeño",
			longitudLado: 2.0,
			areaEsperada: 4.0, // 2 * 2
		},
		{
			nombre:       "lado entero mediano",
			longitudLado: 5.0,
			areaEsperada: 25.0, // 5 * 5
		},
		{
			nombre:       "lado con decimales",
			longitudLado: 2.5,
			areaEsperada: 6.25, // 2.5 * 2.5
		},
		{
			nombre:       "lado con muchos decimales",
			longitudLado: 1.2345,
			areaEsperada: 1.52399025, // 1.2345 * 1.2345
		},
		{
			nombre:       "lado muy grande",
			longitudLado: 1_000_000.0,
			areaEsperada: 1_000_000_000_000.0, // 1e6 * 1e6
		},
		{
			nombre:       "lado igual a cero",
			longitudLado: 0.0,
			areaEsperada: 0.0,
		},
	}

	const tolerancia = 0.000001

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cuadrado := NuevoCuadrado(c.longitudLado)
			areaObtenida := cuadrado.CalcularArea()

			diferencia := areaObtenida - c.areaEsperada
			if diferencia < 0 {
				diferencia = -diferencia
			}

			if diferencia > tolerancia {
				t.Errorf(
					"cálculo incorrecto del área para el caso %q: se esperaba %.6f pero se obtuvo %.6f (lado=%.6f)",
					c.nombre,
					c.areaEsperada,
					areaObtenida,
					c.longitudLado,
				)
			}
		})
	}
}

// TestCalcularPerimetro verifica que el método CalcularPerimetro
// siga exactamente la fórmula P = 4 * l para diferentes valores del lado.
func TestCalcularPerimetro(t *testing.T) {
	type casoPrueba struct {
		nombre            string
		longitudLado      float64
		perimetroEsperado float64
	}

	casos := []casoPrueba{
		{
			nombre:            "lado entero pequeño",
			longitudLado:      2.0,
			perimetroEsperado: 8.0, // 4 * 2
		},
		{
			nombre:            "lado entero mediano",
			longitudLado:      5.0,
			perimetroEsperado: 20.0, // 4 * 5
		},
		{
			nombre:            "lado con decimales",
			longitudLado:      2.5,
			perimetroEsperado: 10.0, // 4 * 2.5
		},
		{
			nombre:            "lado con muchos decimales",
			longitudLado:      1.2345,
			perimetroEsperado: 4.938, // 4 * 1.2345
		},
		{
			nombre:            "lado muy grande",
			longitudLado:      1_000_000.0,
			perimetroEsperado: 4_000_000.0, // 4 * 1e6
		},
		{
			nombre:            "lado igual a cero",
			longitudLado:      0.0,
			perimetroEsperado: 0.0,
		},
	}

	const tolerancia = 0.000001

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cuadrado := NuevoCuadrado(c.longitudLado)
			perimetroObtenido := cuadrado.CalcularPerimetro()

			diferencia := perimetroObtenido - c.perimetroEsperado
			if diferencia < 0 {
				diferencia = -diferencia
			}

			if diferencia > tolerancia {
				t.Errorf(
					"cálculo incorrecto del perímetro para el caso %q: se esperaba %.6f pero se obtuvo %.6f (lado=%.6f)",
					c.nombre,
					c.perimetroEsperado,
					perimetroObtenido,
					c.longitudLado,
				)
			}
		})
	}
}

// TestNuevoCuadradoVerificaAsignacion revisa que el constructor
// NuevoCuadrado guarde correctamente la longitud del lado en la estructura.
func TestNuevoCuadradoVerificaAsignacion(t *testing.T) {
	valoresPrueba := []float64{
		0.0,
		1.0,
		2.5,
		10.75,
	}

	for _, valor := range valoresPrueba {
		cuadrado := NuevoCuadrado(valor)
		if cuadrado.longitudLado != valor {
			t.Errorf(
				"NuevoCuadrado no asignó correctamente la longitud del lado: se esperaba %.6f pero se obtuvo %.6f",
				valor,
				cuadrado.longitudLado,
			)
		}
	}
}

