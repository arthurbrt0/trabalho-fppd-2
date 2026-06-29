package common

import (
	"fmt"
	"math/rand"
)

const (
	N    = 5000
	Seed = 42
)

func GenerateMatrices() (A, B []float64) {
	A = make([]float64, N*N)
	B = make([]float64, N*N)

	rng := rand.New(rand.NewSource(Seed))
	for i := range A {
		A[i] = rng.Float64()
	}
	for i := range B {
		B[i] = rng.Float64()
	}
	return A, B
}

func Multiply(A, B []float64) []float64 {
	C := make([]float64, N*N)
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			sum := 0.0
			for k := 0; k < N; k++ {
				sum += A[i*N+k] * B[k*N+j]
			}
			C[i*N+j] = sum
		}
	}
	return C
}

func MultiplyLocalRows(Arows []float64, rowCount int, B []float64) []float64 {
	localC := make([]float64, rowCount*N)
	for i := 0; i < rowCount; i++ {
		for j := 0; j < N; j++ {
			sum := 0.0
			for k := 0; k < N; k++ {
				sum += Arows[i*N+k] * B[k*N+j]
			}
			localC[i*N+j] = sum
		}
	}
	return localC
}

func RowBounds(rank, nprocs int) (start, count int) {
	base := N / nprocs
	extra := N % nprocs
	if rank < extra {
		count = base + 1
		start = rank * (base + 1)
	} else {
		count = base
		start = extra*(base+1) + (rank-extra)*base
	}
	return start, count
}

func PrintVerification(C []float64) {
	fmt.Printf("\nVerificação (valores nos cantos da matriz C):\n")
	fmt.Printf("  C[0][0]       = %.15f\n", C[0])
	fmt.Printf("  C[0][N-1]     = %.15f\n", C[N-1])
	fmt.Printf("  C[N-1][0]     = %.15f\n", C[(N-1)*N])
	fmt.Printf("  C[N-1][N-1]   = %.15f\n", C[(N-1)*N+(N-1)])

	checksum := 0.0
	for i := range C {
		checksum += C[i]
	}
	fmt.Printf("  Checksum(C)   = %.15f\n", checksum)
}
