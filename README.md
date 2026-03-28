# ATM Management System - Push Swap (Go)

A high-performance data sorting system that utilizes two stacks (**Stack A** and **Stack B**) and a restricted set of operations to sort numbers with maximum efficiency.

---

##  Project Structure

The project follows a modular architecture to ensure clean code and easy debugging:

* **`main.go`**: The entry point. Handles input arguments and selects the optimal sorting algorithm.
* **`algorithm.go`**: Contains the core logic for sorting (`SortThree`, `SortFive`, `RadixSort`).
* **`checker.go`**: A standalone tool that verifies if the instructions from `push-swap` actually sort the stack.
* **`operations/`**: Contains the fundamental stack movements:
    * `rotate.go`: Commands `ra`, `rb`, `rra`, `rrb`.
    * `swap_push.go`: Commands `sa`, `sb`, `pa`, `pb`.
* **`utils/`**: Helper utilities:
    * `parsing.go`: Converts arguments to integers and validates them (checks for duplicates and non-numeric input).

---

##  Sorting Operations

| Command | Description |
| :--- | :--- |
| **sa / sb** | Swap the first 2 elements at the top of Stack A or B. |
| **pa / pb** | Push the first element from one stack to the top of the other. |
| **ra / rb** | Shift all elements of a stack up by 1. The first element becomes the last. |
| **rra / rrb** | Shift all elements of a stack down by 1. The last element becomes the first. |

---

##  Usage Guide (Commands)

### 1. Building the Programs
First, compile the source code into executable binaries:
```bash
# Build Push-Swap (requires both main and algorithm files)
go build -o push-swap main.go algorithm.go

# Build the Checker
go build -o checker checker.go

Το Gemini είπε
Here is the complete README.md in English, designed to be professional, clear, and easy to follow for any auditor.

Markdown
# ATM Management System - Push Swap (Go)

A high-performance data sorting system that utilizes two stacks (**Stack A** and **Stack B**) and a restricted set of operations to sort numbers with maximum efficiency.

---

## 📂 Project Structure

The project follows a modular architecture to ensure clean code and easy debugging:

* **`main.go`**: The entry point. Handles input arguments and selects the optimal sorting algorithm.
* **`algorithm.go`**: Contains the core logic for sorting (`SortThree`, `SortFive`, `RadixSort`).
* **`checker.go`**: A standalone tool that verifies if the instructions from `push-swap` actually sort the stack.
* **`operations/`**: Contains the fundamental stack movements:
    * `rotate.go`: Commands `ra`, `rb`, `rra`, `rrb`.
    * `swap_push.go`: Commands `sa`, `sb`, `pa`, `pb`.
* **`utils/`**: Helper utilities:
    * `parsing.go`: Converts arguments to integers and validates them (checks for duplicates and non-numeric input).

---

## 🛠️ Sorting Operations

| Command | Description |
| :--- | :--- |
| **sa / sb** | Swap the first 2 elements at the top of Stack A or B. |
| **pa / pb** | Push the first element from one stack to the top of the other. |
| **ra / rb** | Shift all elements of a stack up by 1. The first element becomes the last. |
| **rra / rrb** | Shift all elements of a stack down by 1. The last element becomes the first. |

---

## 🚀 Usage Guide (Commands)

### 1. Building the Programs
First, compile the source code into executable binaries:
```bash
# Build Push-Swap (requires both main and algorithm files)
go build -o push-swap main.go algorithm.go

# Build the Checker
go build -o checker checker.go
2. Execution
To see the instructions required to sort a specific set of numbers:

./push-swap "3 1 2"

3. Verification (The Audit Test)
To verify that the algorithm works correctly, pipe the output of push-swap into the checker:


ARG="10 5 2 8 7 1 3 9 4 6"; ./push-swap "$ARG" | ./checker "$ARG"
If successful, the output will be: OK

4. Counting Moves
To measure the efficiency (number of lines) of the algorithm:

Bash
./push-swap "10 5 2 8 7 1 3 9 4 6" | wc -l
```

***How it Works (Step-by-Step)***
# Step 1: Parsing & Validation
- The program receives the numbers as a string or separate arguments. It validates that:

1. Every argument is a valid integer.

2. There are no duplicate numbers.
If validation fails, it prints Error to stderr.

## Step 2: Strategy Selection
Based on the stack size ($N$), the program chooses the most efficient path:
- $N = 2$: Simple swap if needed.
- $N = 3$: Optimized 3-element sort (max 2 moves).
- $N <= 5$: "Push smallest to B" strategy.
- $N > 5$: Radix Sort (Bitwise).

Step 3: The Radix Algorithm (For large lists)
Radix Sort is used for its predictable performance.
1. Coordinate Compression: Since Radix works on bits, we first map the numbers to their relative positions ($0, 1, 2...$). This allows the algorithm to handle negative numbers and large gaps between values.
2. Bitwise Partitioning: We iterate through each bit ($2^0, 2^1, 2^2...$).
3. The Process:If the bit at the current position is 0, we pb (push to B).If the bit is 1, we ra (rotate A to keep it).
4. Re-stacking: After checking all elements for a bit, we pa (push all back to A) and move to the next bit.
