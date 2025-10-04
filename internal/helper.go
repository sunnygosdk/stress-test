package internal

import "fmt"

// PrintProgress exibe a barra de progresso no terminal.
//
// Parâmetros:
// - done: Número de requisições concluidas.
// - total: Número total de requisições.
func PrintProgress(done, total int32) {
	percent := float64(done) / float64(total)
	width := 80

	filled := int(percent * float64(width))
	bar := "[" + string(repeat("#", filled)) + string(repeat("-", width-filled)) + "]"
	fmt.Printf("\r%s %d/%d (%.0f%%)", bar, done, total, percent*100)
}

// repeat cria uma string com o caractere fornecido repetido o número de vezes especificado.
//
// Parâmetros:
// - s: Caractere a ser repetido.
// - count: Número de vezes que o caractere deve ser repetido.
// Retorno:
// - string: String com o caractere repetido o número de vezes especificado.
func repeat(s string, count int) string {
	result := ""
	for range count {
		result += s
	}
	return result
}
