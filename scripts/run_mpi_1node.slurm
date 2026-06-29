#!/bin/bash
#SBATCH --job-name=matmul-mpi-1n
#SBATCH --nodes=1
#SBATCH --ntasks=8
#SBATCH --time=16:00:00
#SBATCH --output=logs/mpi-1n-%j.out

# Ajuste --ntasks para variar o número de processos (ex.: 2, 4, 8, 16).
# Para testar hyperthreading, compare --ntasks com o número de cores físicos do nó.

set -euo pipefail
mkdir -p logs

module purge
module load openmpi

export CGO_ENABLED=1
cd "${SLURM_SUBMIT_DIR:-$PWD}"

go build -o matmul-mpi ./paralelo
mpirun -np "${SLURM_NTASKS}" ./matmul-mpi
