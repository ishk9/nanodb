# NanoDB

A mini database implementation in Go that mimics MySQL functionality on a small scale. This project implements core database concepts from scratch including storage, query parsing, execution, and networking.

## Project Status

🚧 **Under Development** - This is a learning project to understand how databases work internally.

## Features (Planned)

### Core Features
- [ ] SQL query parsing and execution
- [ ] ACID transaction support
- [ ] B+ tree indexing
- [ ] Buffer pool management
- [ ] Write-ahead logging
- [ ] Client-server architecture
- [ ] Concurrent connection handling

### SQL Support
- [ ] DDL: CREATE TABLE, DROP TABLE, ALTER TABLE
- [ ] DML: SELECT, INSERT, UPDATE, DELETE
- [ ] JOIN operations (INNER, LEFT, RIGHT, FULL)
- [ ] WHERE, ORDER BY, GROUP BY, HAVING clauses
- [ ] Index creation and management

### Performance Features
- [ ] Query optimization
- [ ] Connection pooling
- [ ] Prepared statements
- [ ] Query caching

## Project Structure

```
nanodb/
├── cmd/server/           # Main server application
├── internal/            # Private application code
│   ├── storage/         # Storage engine implementation
│   ├── parser/          # SQL query parser
│   ├── executor/        # Query execution engine
│   ├── types/           # Data types and schemas
│   └── network/         # Network layer and protocols
├── pkg/                 # Public packages
│   ├── client/          # Database client library
│   └── protocol/        # Communication protocol
├── testdata/            # Test data files
├── examples/            # Usage examples
├── scripts/             # Build and deployment scripts
└── docs/                # Documentation
```

## Getting Started

### Prerequisites

- Go 1.21 or later
- Make (optional, for using Makefile)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd nanodb
```

2. Install dependencies:
```bash
make deps
```

3. Build the project:
```bash
make build
```

4. Run the server:
```bash
make run
```

### Development

1. Install development tools:
```bash
make install-tools
```

2. Run tests:
```bash
make test
```

3. Run with coverage:
```bash
make test-coverage
```

4. Format code:
```bash
make fmt
```

5. Run linter:
```bash
make lint
```

## Development Phases

This project is broken down into 8 phases over 16 weeks:

1. **Foundation & Core Types** (Weeks 1-2)
2. **Storage Engine** (Weeks 3-4)
3. **Query Parser** (Weeks 5-6)
4. **Query Executor** (Weeks 7-8)
5. **Network Layer** (Weeks 9-10)
6. **Advanced Features** (Weeks 11-12)
7. **Testing and Optimization** (Weeks 13-14)
8. **Production Readiness** (Weeks 15-16)

See [tasks.md](tasks.md) for detailed task breakdown.

## Learning Goals

By building this database, you will understand:

- How databases store and retrieve data
- Query parsing and optimization techniques
- Transaction management and ACID properties
- Indexing strategies and performance optimization
- Network protocols and client-server architecture
- Concurrency control and locking mechanisms
- Storage engines and file formats
- Database recovery and backup strategies

## Contributing

This is a learning project. Feel free to:

- Follow along with the implementation
- Suggest improvements
- Report issues
- Share your own implementations

## License

MIT License - see LICENSE file for details.

## Resources

- [Database Internals](https://www.oreilly.com/library/view/database-internals/9781492040330/) by Alex Petrov
- [Designing Data-Intensive Applications](https://dataintensive.net/) by Martin Kleppmann
- [Database System Concepts](https://www.db-book.com/) by Silberschatz, Korth, and Sudarshan
