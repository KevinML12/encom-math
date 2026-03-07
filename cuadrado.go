package main

// Cuadrado representa una figura geométrica de cuatro lados iguales.
//
// Este código está pensado para acompañar a estudiantes y comunidades
// con poco acceso a tecnología. Por eso usamos nombres de variables
// claros y comentarios que expliquen, con palabras sencillas, lo que
// sucede en cada parte.
type Cuadrado struct {
	// longitudLado representa la medida de uno de los lados del cuadrado.
	//
	// Usamos float64 para permitir valores con decimales, por ejemplo:
	// 1.5, 2.75, 10.0, etc.
	longitudLado float64
}

// NuevoCuadrado crea y devuelve un nuevo cuadrado a partir de la longitud
// de su lado.
//
// Parámetros:
//   - longitudLado: medida de uno de los lados del cuadrado.
//
// Devoluciones:
//   - *Cuadrado: un puntero a una nueva instancia de Cuadrado lista para usar.
func NuevoCuadrado(longitudLado float64) *Cuadrado {
	return &Cuadrado{
		longitudLado: longitudLado,
	}
}

// CalcularArea devuelve el área del cuadrado usando la ecuación:
//
//   A = l^2
//
// donde:
//   - A es el área del cuadrado,
//   - l es la longitud de uno de sus lados.
//
// Dicho de forma simple: "lado por lado".
func (c Cuadrado) CalcularArea() float64 {
	// Multiplicamos la longitud del lado por sí misma.
	// Ejemplo: si longitudLado = 3, entonces área = 3 * 3 = 9.
	return c.longitudLado * c.longitudLado
}

