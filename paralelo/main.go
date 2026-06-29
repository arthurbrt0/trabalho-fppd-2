package main

import (
	"fmt"
	"time"

	"matmul/common"

	mpi "github.com/mnlphlp/gompi"
	"github.com/mnlphlp/gompi/comm"
)

const (
	tagB = 1
	tagA = 2
	tagC = 3
)

func main() {
	mpi.Init()
	defer mpi.Finalize()

	c := mpi.NewComm(true)
	rank := c.GetRank()
	size := c.GetSize()

	if rank == 0 {
		fmt.Printf("Multiplicação de matrizes %dx%d (MPI, %d processos)\n", common.N, common.N, size)
	}

	var A, B []float64
	if rank == 0 {
		A, B = common.GenerateMatrices()
		fmt.Println("Matrizes geradas. Iniciando computação paralela...")
	}

	start := time.Now()

	B = broadcastB(c, rank, size, B)
	localA := distributeA(c, rank, size, A)
	localC := common.MultiplyLocalRows(localA, len(localA)/common.N, B)
	C := gatherC(c, rank, size, localC)

	elapsed := time.Since(start)

	if rank == 0 {
		fmt.Printf("\nTempo de computação paralela: %v\n", elapsed)
		common.PrintVerification(C)
	}
}

func broadcastB(c comm.Communicator, rank, size int, B []float64) []float64 {
	if rank == 0 {
		for dest := 1; dest < size; dest++ {
			c.Send(B, dest, tagB)
		}
		return B
	}

	B = make([]float64, common.N*common.N)
	c.Recv(B, 0, tagB)
	return B
}

func distributeA(c comm.Communicator, rank, size int, A []float64) []float64 {
	_, localCount := common.RowBounds(rank, size)

	if rank == 0 {
		start0, count0 := common.RowBounds(0, size)
		localA := make([]float64, count0*common.N)
		copy(localA, A[start0*common.N:(start0+count0)*common.N])

		for dest := 1; dest < size; dest++ {
			start, count := common.RowBounds(dest, size)
			c.Send(A[start*common.N:(start+count)*common.N], dest, tagA)
		}
		return localA
	}

	localA := make([]float64, localCount*common.N)
	c.Recv(localA, 0, tagA)
	return localA
}

func gatherC(c comm.Communicator, rank, size int, localC []float64) []float64 {
	if rank != 0 {
		c.Send(localC, 0, tagC)
		return nil
	}

	C := make([]float64, common.N*common.N)
	for src := 0; src < size; src++ {
		start, count := common.RowBounds(src, size)
		if src == 0 {
			copy(C[start*common.N:(start+count)*common.N], localC)
			continue
		}

		buf := make([]float64, count*common.N)
		c.Recv(buf, src, tagC)
		copy(C[start*common.N:(start+count)*common.N], buf)
	}
	return C
}
