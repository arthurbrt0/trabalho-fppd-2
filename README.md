# T2 — Multiplicação de Matrizes com MPI

Trabalho de Processamento Paralelo (FPPD — PUCRS). Implementação em Go da multiplicação ingênua de matrizes quadradas `N×N` (`N = 5000`), com versão sequencial (baseline) e versão paralela via MPI (`github.com/mnlphlp/gompi`).

## Estrutura

```
.
├── go.mod
├── common/          # geração de matrizes, multiplicação e verificação
├── sequencial/      # baseline sequencial
├── paralelo/        # versão MPI
└── scripts/         # exemplos de jobs SLURM
```

## Modelo paralelo

**Mestre-Escravo com decomposição por linhas.**

- O processo 0 (mestre) gera as matrizes `A` e `B` (seed fixa `42`).
- `B` é replicada em todos os processos (rank 0 envia para os demais).
- As linhas de `A` são divididas entre os processos; o último pode receber linhas extras se `N` não for divisível por `P`.
- Cada processo calcula o bloco de linhas correspondente de `C`.
- Os blocos de `C` são enviados de volta ao rank 0, que imprime a verificação.

O tempo medido inclui distribuição, computação e coleta. Geração das matrizes e impressão dos resultados ficam fora da medição.

## Pré-requisitos (cluster Atlântica)

Consulte o repositório de referência **lad-go-mpi** da disciplina para a configuração exata do ambiente no cluster.

Em geral:

1. OpenMPI instalado e disponível via `module load`.
2. Go com `CGO_ENABLED=1`.
3. Headers do OpenMPI acessíveis ao `pkg-config` (o `gompi` usa `#cgo pkg-config: ompi`).

## Compilação

No diretório raiz do projeto:

```bash
module purge
module load openmpi    # ajuste conforme lad-go-mpi
export CGO_ENABLED=1

go mod download

go build -o matmul-seq ./sequencial
go build -o matmul-mpi ./paralelo
```

> **Nota:** o pacote `gompi` não compila em Windows. Compile e execute no cluster Linux.

## Execução

### Sequencial (baseline)

```bash
./matmul-seq
```

### Paralelo (MPI)

```bash
mpirun -np 4 ./matmul-mpi
```

Para múltiplos nós via SLURM, use `srun` ou `mpirun` dentro de um script `sbatch` (ver `scripts/`).

## Jobs SLURM (exemplos)

Limites de walltime por número de nós (cluster Atlântica):

| Nós | Walltime máximo |
|-----|-----------------|
| 1   | 16:00:00        |
| 2   | 08:00:00        |
| 4   | 04:00:00        |
| 8   | 02:00:00        |
| 16  | 01:00:00        |

Scripts de exemplo em `scripts/`:

- `run_seq.slurm` — baseline sequencial
- `run_mpi_1node.slurm` — MPI em 1 nó (variar `-n`)
- `run_mpi_multinode.slurm` — MPI em múltiplos nós

Submissão:

```bash
sbatch scripts/run_seq.slurm
sbatch scripts/run_mpi_1node.slurm
```

Ajuste partição, módulos e caminhos conforme o ambiente do cluster.

## Verificação de corretude

Ambas as versões usam seed `42`. Compare a saída de verificação (cantos da matriz `C` e checksum) — os valores devem ser idênticos entre sequencial e paralelo.

## Experimentos sugeridos (relatório)

Execute cada configuração pelo menos 3 vezes e use a **mediana** do tempo.

Exemplos de configurações (mínimo 8, incluindo sequencial):

| Fator            | Exemplo                                              |
|------------------|------------------------------------------------------|
| Escalabilidade   | 1 nó, P = 1, 2, 4, 8, 16 processos                  |
| Rede             | P fixo em 1 nó vs. P distribuído em 2+ nós          |
| Hyperthreading   | P = cores físicos vs. P > cores físicos no mesmo nó |

Speedup: `Sp = Ts / Tp` (Ts = tempo sequencial mediano).  
Eficiência: `E = Sp / P`.
