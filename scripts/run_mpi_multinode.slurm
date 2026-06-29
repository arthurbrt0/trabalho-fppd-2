#!/bin/bash
#SBATCH --job-name=matmul-mpi-mn
#SBATCH --nodes=2
#SBATCH --ntasks=8
#SBATCH --ntasks-per-node=4
#SBATCH --time=08:00:00
#SBATCH --output=logs/mpi-mn-%j.out

# Compare com run_mpi_1node.slurm usando o mesmo número total de processos
# para isolar o impacto da comunicação inter-nós.

set -euo pipefail
mkdir -p logs

module purge
module load openmpi

export CGO_ENABLED=1
cd "${SLURM_SUBMIT_DIR:-$PWD}"

go build -o matmul-mpi ./paralelo
srun ./matmul-mpi
