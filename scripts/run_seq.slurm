#!/bin/bash
#SBATCH --job-name=matmul-seq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --time=16:00:00
#SBATCH --output=logs/seq-%j.out

# Ajuste a partição e os módulos conforme lad-go-mpi / cluster Atlântica.
# #SBATCH --partition=nome_da_particao

set -euo pipefail
mkdir -p logs

module purge
module load openmpi

export CGO_ENABLED=1
cd "${SLURM_SUBMIT_DIR:-$PWD}"

go build -o matmul-seq ./sequencial
./matmul-seq
