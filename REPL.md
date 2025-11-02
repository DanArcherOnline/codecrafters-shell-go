# 🐚 Project Shell: Understanding the REPL Loop

This project implements a basic shell environment. Its core functionality is driven by the **REPL (Read-Eval-Print-Loop)** cycle, which allows for continuous, interactive command execution.

---

## 🔁 The REPL Cycle Explained

The REPL loop is the fundamental structure that handles user interaction, command processing, and result display. It constantly cycles through four distinct stages:

### 1. 📖 Read (Input Acquisition)

**Responsibility:** To safely capture the command typed by the user.

* **Waits** for user input (a command string) terminated by the Enter key.
* Handles basic **terminal I/O** and may include features like line editing, cursor control, and command history recall.
* **Result:** A raw string of characters representing the command (e.g., `"ls -l /tmp"`).

### 2. 🧠 Eval (Execution & Interpretation)

**Responsibility:** To interpret the input and execute the corresponding command.

* **Parsing:** The raw string is broken down into tokens, arguments, and recognized syntax (e.g., pipes `|`, redirects `>`, variable expansions `$VAR`).
* **Command Type Check:** Determines if the command is a **built-in** (internal shell function like `cd` or `exit`) or an **external program** (a file located via the `$PATH` environment variable).
* **Execution:**
    * For **built-ins**, the shell executes the relevant internal function.
    * For **external programs**, the shell typically creates a new process (`fork`) and executes the program (`exec`).
* **Result:** A generated output stream (**stdout**), an error stream (**stderr**), and an exit status code.

### 3. 🖥️ Print (Output Display)

**Responsibility:** To present the results of the evaluation back to the user.

* Takes the **stdout** and **stderr** streams generated during the Eval step.
* Writes this output to the **standard output** device (the terminal screen) for the user to view.
* Ensures a clear, formatted display of the command's results.

### 4. 🔄 Loop (Continuation)

**Responsibility:** To restart the cycle and maintain continuous interaction.

* After printing the results, the loop returns execution control to the **Read** step.
* The shell's prompt reappears, indicating it is ready to accept the next command.
* The cycle continues until an explicit **exit condition** is met (e.g., the user runs the `exit` command or sends an End-of-File signal like Ctrl+D).