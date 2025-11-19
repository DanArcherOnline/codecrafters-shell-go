[![progress-banner](https://backend.codecrafters.io/progress/shell/c4fd698b-f503-4fbc-8905-b4a63c9a8c64)](https://app.codecrafters.io/users/codecrafters-bot?r=2qF)

This is a starting point for Go solutions to the
["Build Your Own Shell" Challenge](https://app.codecrafters.io/courses/shell/overview).

In this challenge, you'll build your own POSIX compliant shell that's capable of
interpreting shell commands, running external programs and builtin commands like
cd, pwd, echo and more. Along the way, you'll learn about shell command parsing,
REPLs, builtin commands, and more.

**Note**: If you're viewing this repo on GitHub, head over to
[codecrafters.io](https://codecrafters.io) to try the challenge.

# Passing the first stage

The entry point for your `shell` implementation is in `app/main.go`. Study and
uncomment the relevant code, and push your changes to pass the first stage:

```sh
git commit -am "pass 1st stage" # any msg
git push origin master
```

Time to move on to the next stage!

# Stage 2 & beyond

Note: This section is for stages 2 and beyond.

1. Ensure you have `go (1.24)` installed locally
1. Run `./your_program.sh` to run your program, which is implemented in
   `app/main.go`.
1. Commit your changes and run `git push origin master` to submit your solution
   to CodeCrafters. Test output will be streamed to your terminal.

# Architecture

This shell implementation follows a clean REPL (Read-Execute-Print Loop) architecture with three main phases:

## Class Diagram

```mermaid
classDiagram
    %% Main Entry Point
    class Main {
        +main()
    }

    %% Read Package - READ Phase
    class Reader {
        +NewReader() *Reader
        +Read() string, error
    }

    class Input {
        +NewInput(scanner) *Input
        +Capture() string, error
    }

    %% Execute Package - EXECUTE Phase
    class Executor {
        +NewExecutor() *Executor
        +Execute(input string) *ExecutionResult
    }

    class ExecutionResult {
        +Output: string
        +StdOutPrinter: StdPrinter
        +StdErr: string
        +StdErrPrinter: StdPrinter
        +NeedsPrinting: bool
    }

    class Tokenizer {
        +NewTokenizer(input string) *Tokenizer
        +Tokenize() []Token
    }

    class Token {
        +Type: TokenType
        +Fragments: []Fragment
        +RawValue: string
        +Value() string
    }

    class Fragment {
        +Value: string
        +Status: QuotingStatus
    }

    class Expander {
        +NewExpander() *Expander
        +Expand(tokens []Token) []Token
    }

    class Resolver {
        +NewResolver(cmds *Commands) *Resolver
        +Resolve(tokens []Token) *ResolvedCommand
    }

    class ResolvedCommand {
        +Name: string
        +Args: []string
        +Type: CommandType
        +Builtin: CommandFunc
        +Path: string
        +StdOut: StdPrinter
        +StdErr: StdPrinter
    }

    class Runner {
        +NewRunner() *Runner
        +Run(cmd *ResolvedCommand) *RunResult
    }

    class RunResult {
        +StdOut: string
        +StdErr: string
        +NeedsPrinting: bool
    }

    %% Commands Package
    class Commands {
        +NewCommands() *Commands
        +Get(name string) CommandFunc, bool
        +Exists(name string) bool
        +Exit(args []string) string, error
        +Echo(args []string) string, error
        +Type(args []string) string, error
        +Pwd(args []string) string, error
        +Cd(args []string) string, error
    }

    class GetExecutablesPath {
        <<function>>
        +GetExecutablesPath(name string) string, bool
    }

    %% Print Package - PRINT Phase
    class Printer {
        +NewPrinter(strategy StdPrinter) *Printer
        +Print(output string)
    }

    class StdPrinter {
        <<interface>>
        +Print(output string) error
        +Writer() io.Writer
    }

    class ConsolePrinter {
        +NewConsolePrinter() *ConsolePrinter
        +NewConsoleStderrPrinter() *ConsolePrinter
        +Print(output string) error
        +Writer() io.Writer
    }

    class FilePrinter {
        +NewFilePrinter(filePath string, append bool) *FilePrinter
        +Print(output string) error
        +Writer() io.Writer
        +Close() error
    }

    %% Enumerations
    class TokenType {
        <<enumeration>>
        TokenWord
        OutputRedirection
        ErrRedirection
        OutputAppend
        ErrAppend
    }

    class QuotingStatus {
        <<enumeration>>
        Unquoted
        SingleQuoted
        DoubleQuoted
        EscapedContent
    }

    class CommandType {
        <<enumeration>>
        BuiltinCommand
        ExternalCommand
        UnknownCommand
    }

    class CommandFunc {
        <<type>>
        func([]string) (string, error)
    }

    %% Relationships
    Main --> Reader : uses
    Main --> Executor : uses
    Main --> Printer : uses

    Reader --> Input : has

    Executor --> Expander : has
    Executor --> Resolver : has
    Executor --> Runner : has
    Executor ..> Tokenizer : creates
    Executor ..> ExecutionResult : returns

    Tokenizer --> Token : creates
    Token --> Fragment : contains
    Token --> TokenType : has
    Fragment --> QuotingStatus : has

    Expander ..> Token : processes
    Expander ..> Fragment : processes

    Resolver --> Commands : has
    Resolver --> ResolvedCommand : creates
    Resolver --> StdPrinter : creates
    ResolvedCommand --> CommandType : has
    ResolvedCommand --> CommandFunc : references
    ResolvedCommand --> StdPrinter : has

    Runner ..> ResolvedCommand : executes
    Runner --> RunResult : returns

    Commands --> CommandFunc : stores
    Commands ..> GetExecutablesPath : uses

    Printer --> StdPrinter : uses
    StdPrinter <|.. ConsolePrinter : implements
    StdPrinter <|.. FilePrinter : implements
    ExecutionResult --> StdPrinter : contains
```

## Architecture Overview

**Main Components:**
1. **READ Phase**: `Reader` and `Input` handle user input
2. **EXECUTE Phase**: `Executor` orchestrates a 4-step pipeline:
   - **Tokenize**: `Tokenizer` parses input into `Token` objects with `Fragment`s, including redirection operators (`>`, `>>`, `2>`, `2>>`)
   - **Expand**: `Expander` processes quotes and tilde expansion on tokens
   - **Resolve**: `Resolver` determines command type using `Commands` registry and processes redirections to create `StdPrinter` strategies
   - **Run**: `Runner` executes the `ResolvedCommand` and returns `RunResult` with stdout/stderr output
3. **PRINT Phase**: `Printer` uses `StdPrinter` strategy pattern to output results (console or file redirection)

**Key Design Patterns:**
- **Pipeline Pattern**: The Executor implements a clear pipeline (Tokenize → Expand → Resolve → Run)
- **Strategy Pattern**: 
  - Commands are registered as functions (`CommandFunc`) in a registry
  - Output uses `StdPrinter` interface with `ConsolePrinter` and `FilePrinter` implementations
- **Enum Types**: `TokenType` (including redirection types), `QuotingStatus`, and `CommandType` define state machines

**Key Features:**
- **Redirection Support**: Tokenizer recognizes redirection operators (`>`, `>>`, `2>`, `2>>`) as separate token types
- **Output Strategy**: `ResolvedCommand` includes `StdOut` and `StdErr` printers that are determined during resolution based on redirection tokens
- **Execution Result**: `Executor.Execute()` returns `ExecutionResult` containing separate stdout/stderr output and their respective printing strategies
- **External Command Handling**: External commands write directly to their configured printers, while builtin commands return output that needs to be printed
