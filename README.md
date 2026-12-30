# Distributed Systems — Go Labs

![Go Version](https://img.shields.io/badge/Go-1.27.2-00ADD8?logo=go&logoColor=white)
![Coursework](https://img.shields.io/badge/University-Coursework-blue)

Laboratory implementations in Go for the Distributed Systems course (4th Year BSc Computer Science & Information Technology, Faculty of Mathematics and Computer Science, University of Bucharest). Each lab is organized as a standalone Go module using only the standard library, modeling distributed nodes and message passing with goroutines and channels.

## Lab Index

| Lab | Topic | Key Concepts / Go Primitives | Directory |
| :--- | :--- | :--- | :--- |
| **Lab 1** | Go Fundamentals | Arrays, slices, maps, bubble sort, `sort.Slice`, error handling, file I/O (`os.ReadFile`), word frequency counting | [`lab1/`](lab1/) |
| **Lab 2** | Concurrency & Channel Communication | Goroutines, unbuffered & buffered channels, directional channels, `chan struct{}` signaling, `select`, `close()` broadcast, 2-robot race & 2D coordinate exchange, `sync.WaitGroup` | [`lab2/`](lab2/) |
| **Lab 3** | Clock Synchronization & Logical Clocks | Cristian's algorithm (4-timestamp offset & RTT estimation via `time`), Lamport logical clocks (`Tick`/`Send`/`Receive`) on a 3-process ring, total event ordering (`sort.Slice`) | [`lab3/`](lab3/) |
| **Lab 4** | Leader Election & Distributed Majority Voting | Ring flooding / LCR with termination broadcast (`ex1`), diameter-bounded flooding on strongly connected directed graphs (`ex2`), iterative averaging majority voting on a ring (`ex3`), `sync.WaitGroup` | [`lab4/`](lab4/) |
| **Lab 5** | Distributed Geometric Consensus (Mobile Robots) | All-to-all mesh channels, synchronous rounds, visibility-radius 2D centroid averaging (`math.Hypot`), file/`stdin` input (`input.txt`), `sync.WaitGroup` | [`lab5/`](lab5/) |
| **Lab 6** | Fault-Tolerant Consensus (FloodSet *s*-robust) | Strongly connected directed graph diameter (`diametru` BFS), synchronous flooding rounds (`(s + 1) * diam(G)`), simulated crash faults with partial broadcasts, set union (`Memory` map), `sync.WaitGroup` | [`lab6/`](lab6/) |
| **Lab 7** | Byzantine Fault-Tolerant Consensus (Phase King) | Synchronous binary Phase King algorithm (`byzFlood`, `n > 4s`, `s + 2` two-round phases) with simulated Byzantine nodes, per-node buffered inbox channels, `sync.WaitGroup` | [`lab7/`](lab7/) |
| **Lab 8** | Data Replication & Consistency Protocols | Blocking primary-backup Remote-Write (`ex1`), Local-Write with dynamic primary transfer (`TRANSFER`/`PRIMAR`) and explicit `SYNC` (`ex2`), actor-style channel loops, unit tests (`testing`) | [`lab8/`](lab8/) |
| **Lab 9** | Collaborative Editing (Operational Transformation) | Central server + `n` clients over `chan Message`, UTF-8 `[]rune` documents, Inclusion Transformation (`transform` / `IT`) with `INS`/`DEL`/`noop`, local buffer transform on `SYNC` | [`lab9/`](lab9/) |
| **Lab 10** | Gossip & Epidemic Protocols | Synchronous Push SI epidemic dissemination with BFS connectivity check & non-blocking `select` inbox drain (`ex1`), Push-Pull Average Gossip with convergence check (`ex2`), seeded `math/rand`, unit & integration tests (`testing`) | [`lab10/`](lab10/) |
| **Lab 11** | Distributed Linear Systems (Projected Consensus) | Projected Consensus Algorithm (ACP) on undirected graphs over bidirectional buffered channels, local degree exchange for Metropolis-Hastings doubly stochastic weights, orthogonal hyperplane projection, `sync.WaitGroup` | [`lab11/`](lab11/) |

## How to Run & Test

Each lab directory is a standalone Go module targeting Go `1.27.2` (except `lab4`, which specifies `go 1.21` in `go.mod`). Verify your local toolchain first:

```bash
go version
```

### Interactive Menu Labs (`lab1`, `lab2`, `lab3`, `lab4`, `lab8`, `lab10`)

Exercises within these modules are split across `ex*.go` files in `package main`, so run the package with `.` rather than `main.go`:

```bash
cd lab1 && go run .
```

Replace `lab1` with `lab2`, `lab3`, `lab4`, `lab8`, or `lab10` to launch that lab's CLI menu.

### Standalone Labs (`lab5`, `lab6`, `lab7`, `lab9`, `lab11`)

- **`lab5`**: Automatically reads `input.txt` when executed inside `lab5/` (or falls back to `stdin`):

  ```bash
  cd lab5 && go run .
  ```

- **`lab6`**: Reads `n` and `s`, the `n` token values, and the `n` adjacency lists of a strongly connected directed graph from `stdin`:

  ```bash
  cd lab6 && printf '7 3\n10 20 30 40 50 60 70\n1 2 3 4\n2 3 4 5\n3 4 5 6\n4 5 6 0\n5 6 0 1\n6 0 1 2\n0 1 2 3\n' | go run .
  ```

- **`lab7`**: Reads `n` and `s` (`n > 4s`, `s >= 0`) followed by `n` binary initial values from `stdin`:

  ```bash
  cd lab7 && printf '5 1\n1 1 1 0 1\n' | go run .
  ```

- **`lab9`**: Reads `n` and `m` followed by `m` commands (`INS id pos char`, `DEL id pos`, `READ id`, or `SYNC`) from `stdin`:

  ```bash
  cd lab9 && printf '2 10\nINS 0 0 a\nINS 0 1 b\nSYNC\nINS 0 0 X\nDEL 1 1\nREAD 0\nREAD 1\nSYNC\nREAD 0\nREAD 1\n' | go run .
  ```

- **`lab11`**: Reads `m`, `n`, `e`, and `T`, then `m` equations (`a_i,0 ... a_i,n-1 b_i`) and `e` undirected edges (`u v`) from `stdin`:

  ```bash
  cd lab11 && printf '3 2 3 50\n1 1 2\n1 -1 0\n2 3 5\n0 1\n1 2\n0 2\n' | go run .
  ```

### Running Unit Tests

`lab8` and `lab10` include Go test suites:

```bash
cd lab8 && go test -v ./...
cd lab10 && go test -v ./...
```
