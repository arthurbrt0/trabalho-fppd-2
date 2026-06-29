package main

import (
	"fmt"
	"time"

	"matmul/common"
)

func main() {
	fmt.Printf("Multiplicação de matrizes %dx%d (sequencial)\n", common.N, common.N)

	A, B := common.GenerateMatrices()
	fmt.Println("Matrizes geradas. Iniciando multiplicação...")

	start := time.Now()
	C := common.Multiply(A, B)
	elapsed := time.Since(start)

	fmt.Printf("\nTempo de computação: %v\n", elapsed)
	common.PrintVerification(C)
}
