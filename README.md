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
        +NewReader(rl, completer) *Reader
        +Read() string, error
        +Close() error
    }

    class Input {
        +NewInput(rl, completer) *Input
        +Capture() string, error
        +Close() error
    }

    class AutoCompleter {
        +NewAutoCompleter(cmds, rl) *AutoCompleter
        +Do(line, cursorPos) [][]rune, int
    }

    class AutoCompleterCache {
        +NewAutoCompleterCache(cmds) *AutoCompleterCache
        +FindMatches(prefix) []string
        +FindLongestCommonPrefix(prefix) string
    }

    class Trie {
        +New() *Trie
        +Insert(word)
        +FindAllWithPrefix(prefix) []string
        +Clear()
    }

    %% Execute Package - EXECUTE Phase
    class Executor {
        +NewExecutor() *Executor
        +Execute(input string) *CommandFailure
    }

    class Lexer {
        +NewLexer() *Lexer
        +Tokenize(input string) []Token
        +quotingState: QuotingState
        +inEscape: bool
    }

    class Token {
        +Type: TokenType
        +Lexeme: string
    }

    class Parser {
        +NewParser() *Parser
        +Parse(tokens []Token) *AbstractSyntaxTree, error
    }

    class AbstractSyntaxTree {
        +Name: string
        +Args: []string
        +Type: CommandType
        +FilePath: string
        +Redirections: []Redirection
    }

    class Redirection {
        +FD: int
        +Op: RedirectionType
        +Target: string
    }

    class Expander {
        +NewExpander() *Expander
        +Expand(ast *AbstractSyntaxTree)
    }

    class CommandLookup {
        +NewCommandLookup(cmds) *CommandLookup
        +DetermineCommandType(ast *AbstractSyntaxTree)
    }

    class RedirectionHandler {
        +NewRedirectionHandler() *RedirectionHandler
        +HandleRedirections(ast, cmds) ExecutableCommand, error
    }

    class ExecutableCommand {
        <<interface>>
        +Execute()
        +Close() error
    }

    class BuiltinExecutable {
        +builtinFunc: CommandFunc
        +args: []string
        +stdout: io.Writer
        +stderr: io.Writer
        +fileHandles: []*os.File
        +Execute()
        +Close() error
    }

    class ExternalExecutable {
        +cmd: *exec.Cmd
        +fileHandles: []*os.File
        +Execute()
        +Close() error
    }

    class ProcessManager {
        +NewProcessManager() *ProcessManager
        +exec(executable ExecutableCommand) *CommandFailure
    }

    class CommandFailure {
        +Message: string
    }

    %% Commands Package
    class Commands {
        +NewCommands() *Commands
        +Get(name string) CommandFunc, bool
        +Exists(name string) bool
        +GetAll() []string
        +Exit(args []string) string, error
        +Echo(args []string) string, error
        +Type(args []string) string, error
        +Pwd(args []string) string, error
        +Cd(args []string) string, error
    }

    class FindExecutablesPath {
        <<function>>
        +FindExecutablesPath(name string) string, bool
    }

    %% Print Package - PRINT Phase
    class Printer {
        +NewPrinter() *Printer
        +Print(output string)
    }

    %% Enumerations
    class TokenType {
        <<enumeration>>
        TokenWord
        RedirectionOut
        RedirectionErr
        AppendOut
        AppendErr
    }

    class QuotingState {
        <<enumeration>>
        Unquoted
        SingleQuoted
        DoubleQuoted
    }

    class RedirectionType {
        <<enumeration>>
        RedirOverwrite
        RedirAppend
    }

    class CommandType {
        <<enumeration>>
        CommandNotFound
        BuiltinCommand
        ExternalCommand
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
    Input --> AutoCompleter : uses
    AutoCompleter --> AutoCompleterCache : has
    AutoCompleterCache --> Trie : uses
    AutoCompleterCache --> Commands : references

    Executor --> Lexer : has
    Executor --> Parser : has
    Executor --> Expander : has
    Executor --> CommandLookup : has
    Executor --> RedirectionHandler : has
    Executor --> ProcessManager : has
    Executor --> Commands : has
    Executor ..> CommandFailure : returns

    Lexer --> Token : creates
    Lexer --> QuotingState : uses
    Token --> TokenType : has

    Parser --> AbstractSyntaxTree : creates
    AbstractSyntaxTree --> Redirection : contains
    AbstractSyntaxTree --> CommandType : has
    Redirection --> RedirectionType : has

    Expander ..> AbstractSyntaxTree : modifies

    CommandLookup --> Commands : has
    CommandLookup ..> AbstractSyntaxTree : modifies
    CommandLookup ..> FindExecutablesPath : uses

    RedirectionHandler ..> AbstractSyntaxTree : processes
    RedirectionHandler --> ExecutableCommand : creates
    RedirectionHandler --> Commands : uses
    ExecutableCommand <|.. BuiltinExecutable : implements
    ExecutableCommand <|.. ExternalExecutable : implements
    BuiltinExecutable --> CommandFunc : uses

    ProcessManager ..> ExecutableCommand : executes
    ProcessManager ..> CommandFailure : returns

    Commands --> CommandFunc : stores
```

## Architecture Overview

**Main Components:**
1. **READ Phase**: `Reader` and `Input` handle user input using the `readline` library
   - `AutoCompleter` provides tab completion for builtin and external commands
   - `AutoCompleterCache` maintains a `Trie` data structure for efficient prefix matching
   - Cache automatically refreshes when PATH environment variable changes
2. **EXECUTE Phase**: `Executor` orchestrates a 5-step pipeline:
   - **Tokenize**: `Lexer` parses input into `Token` objects with `Type` and `Lexeme`, recognizing redirection operators (`>`, `>>`, `2>`, `2>>`) as separate token types. The `Lexer` maintains a `QuotingState` (Unquoted, SingleQuoted, DoubleQuoted) to properly handle quoted content and escape sequences
   - **Parse**: `Parser` converts tokens into an `AbstractSyntaxTree` (AST) containing command name, arguments, and redirections
   - **Expand**: `Expander` processes tilde expansion (`~`) in command arguments and redirection targets
   - **Command Lookup**: `CommandLookup` determines command type (Builtin, External, or NotFound) by checking the `Commands` registry and PATH environment variable
   - **Handle Redirections**: `RedirectionHandler` processes redirections and creates `ExecutableCommand` implementations (`BuiltinExecutable` or `ExternalExecutable`) with appropriate file handles
   - **Execute**: `ProcessManager` executes the `ExecutableCommand` and handles cleanup
3. **PRINT Phase**: `Printer` outputs command failures to stdout

**Key Design Patterns:**
- **Pipeline Pattern**: The Executor implements a clear pipeline (Tokenize → Parse → Expand → Command Lookup → Handle Redirections → Execute)
- **Command Registry Pattern**: Builtin commands are registered as functions (`CommandFunc`) in the `Commands` registry
- **Interface Pattern**: `ExecutableCommand` interface allows polymorphic execution of builtin and external commands
- **State Machine**: `Lexer` uses `QuotingState` internally to track quoting context during tokenization (Unquoted, SingleQuoted, DoubleQuoted), enabling proper handling of quoted strings and escape sequences
- **Enum Types**: `TokenType`, `RedirectionType`, and `CommandType` define state machines

**Key Features:**
- **Redirection Support**: `Lexer` recognizes redirection operators (`>`, `>>`, `2>`, `2>>`) as separate token types, which are parsed into `Redirection` structs with file descriptor, operation type, and target path
- **File Redirection**: Redirections are handled by opening files and setting them as stdout/stderr for commands. File handles are properly closed after execution
- **Builtin vs External Commands**: Builtin commands are executed via function calls, while external commands are executed via `exec.Command`. Both implement the `ExecutableCommand` interface
- **Auto-completion**: Tab completion supports both builtin commands and external executables found in PATH, with intelligent prefix matching using a Trie data structure
- **Error Handling**: Command failures are returned as `CommandFailure` structs with error messages
