# 🌐 Audit Log Analyzer

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v2.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> Infrastructure tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`infrastructure` `devops` `cli` `golang` `io`

---

## What is Audit-Log-Analyzer?

**Audit-Log-Analyzer** is an infrastructure tool for monitoring, inspecting, and managing systems and services.

## Features

- ✅ Streaming file processing
- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/Audit-Log-Analyzer.git
cd Audit-Log-Analyzer

# Build
go build -o audit-log-analyzer .

# Run
./audit-log-analyzer Usage: audit-analyzer <audit.log>
```

### Or directly with `go run`:
```bash
go run main.go Usage: audit-analyzer <audit.log>
```

## Usage

```bash
# Basic usage
./audit-log-analyzer Usage: audit-analyzer <audit.log>

# With flags
./audit-log-analyzer Usage: audit-analyzer <audit.log> value Usage: audit-analyzer <audit.log>
```

### Example Output

```
$ ./audit-log-analyzer Usage: audit-analyzer <audit.log>
Usage: audit-analyzer <audit.log>
Error:
Audit Log Analysis
```

## Project Structure

```
Audit-Log-Analyzer/
  main.go          # Entry point (45 lines)
  go.mod            # Go module definition
  go.sum            # Dependency checksums
  README.md         # This file
  LICENSE           # MIT License
  CHANGELOG.md      # Version history
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Built with ❤️ by [AetherCodeHQ](https://github.com/AetherCodeHQ)
