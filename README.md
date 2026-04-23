<img alt="oktologo" src="/docs/oktobanner.png" height="300" width="auto">

# Okto | LSM-Tree Storage Engine

![Go](https://img.shields.io/badge/go-1.25+-blue.svg)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

A **minimal, high-performance, key-value storage engine** built in Go, implementing the Log-Structured Merge Tree architecture. This project is designed for my bachelor thesis, learning database internals and can be extended for real-world use.

---

## Features

| Feature               | Status       | Notes                                     |
|-----------------------|--------------|-------------------------------------------|
| **Memtable**          |  Implemented | In-memory write buffer with WAL.          |
| **SSTables**          |  Implemented | Immutable files on disk.                  |
| **Bloom Filters**     |  Implemented | Optimize read performance.                |
| **Compaction**        |  Implemented | Merge SSTables to reduce fragmentation.   |
| **Range Queries**     |  In Progress | Basic range scan support.                 |
| **Compression**       |  Planned     | Add Snappy/Zstd for SSTables.             |
| **Concurrent Reads**  |  Planned     | Use `sync.RWMutex` for thread safety.     |
| **Networking**        |  Planned     | Add gRPC/HTTP API.                        |

---

## Quick Start

### Prerequisites
- Go 1.25+

### Install
```bash
git clone https://github.com/exodru/okto.git
cd okto
go mod tidy
```

### Run
```
make build       # Build the CLI
./bin/okto       # Run the CLI
```

### Example usage
```
# Put a key-value pair
./bin/okto put key1 value1

# Get a value
./bin/okto get key1

# Run benchmarks
make bench

# Run tests
make test
```
