# OceanMid

OceanMid is a CLI tool written in Go to interact with [Ollama](https://ollama.ai/) models like Gemma directly from your terminal.

## Prerequisites

1.  **Go:** Installed on your system.
2.  **Ollama:** Installed and running.
3.  **Model:** Pull the gemma model (or any other) using:
    ```bash
    ollama pull gemma
    ```

## Installation

To install the CLI globally on your system:

```bash
go install ./cmd/oceanmid
```

Alternatively, you can build it:

```bash
go build -o oceanmid ./cmd/oceanmid
```

## Usage

### Ask a question (using default 'gemma' model)

```bash
oceanmid ask "What is the capital of France?"
```

### Specify a different model

```bash
oceanmid ask "How do I make a cake?" --model llama3
```

### Help

```bash
oceanmid --help
```
