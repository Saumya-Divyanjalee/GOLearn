# Go Language - Variables (Complete Theory Notes)
### Beginner to Interview Level
### English Only (No Code)

---

# Table of Contents

1. Introduction to Variables
2. What is a Variable?
3. Why Do We Need Variables?
4. How Variables Work in Memory
5. Characteristics of Variables
6. Variable Naming Rules
7. Variable Declaration
8. Data Types
9. Zero Values
10. Type Inference
11. Short Variable Declaration (`:=`)
12. Multiple Variable Declaration
13. Constants
14. Variable Scope
15. Global vs Local Variables
16. Variable Shadowing
17. Variable Lifetime
18. Type Conversion
19. Mutable vs Immutable
20. Best Practices
21. Common Mistakes
22. Advantages of Variables
23. Disadvantages
24. Interview Questions and Answers
25. Quick Revision
26. Summary

---

# 1. Introduction to Variables

Variables are one of the most fundamental concepts in programming.

Every application stores information such as:

- User names
- Passwords
- Prices
- Scores
- Temperatures
- Dates
- Product information

All of this information is stored inside variables while the program is running.

Without variables, a program cannot store or manipulate data.

---

# 2. What is a Variable?

A **variable** is a named memory location that stores data during program execution.

A variable allows a program to remember information, process it, and change it whenever necessary.

Think of a variable as a labelled storage box where information can be placed and updated.

---

# 3. Why Do We Need Variables?

Variables are used to:

- Store data
- Process information
- Perform calculations
- Accept user input
- Save temporary values
- Pass data between functions
- Track application state
- Control program behaviour

Without variables, every value would have to be written repeatedly, making programs impossible to manage.

---

# 4. How Variables Work in Memory

When a variable is created:

1. The operating system allocates memory.
2. The variable receives a unique memory location.
3. A value is stored in that location.
4. The program accesses the value using the variable's name instead of the memory address.

Every variable has four important components:

- Name
- Data Type
- Value
- Memory Address

---

# 5. Characteristics of Variables

Every variable contains the following properties.

## Variable Name

The identifier used to access the stored value.

Examples:

- studentName
- age
- totalMarks

---

## Data Type

Specifies what kind of value the variable stores.

Examples include:

- Integer
- Float
- String
- Boolean

---

## Value

The actual information stored inside the variable.

Examples:

- 25
- "John"
- true
- 99.5

---

## Memory Address

Every variable occupies a unique location in RAM.

The compiler manages this automatically.

---

# 6. Variable Naming Rules

A variable name must:

- Begin with a letter or underscore (_)
- Not begin with a number
- Contain no spaces
- Avoid special characters
- Be unique within its scope
- Be case-sensitive

Examples:

- age
- Age
- AGE

These represent three different variables.

---

# Naming Conventions

Use meaningful names.

Good examples:

- customerName
- employeeSalary
- totalAmount
- loginStatus

Poor examples:

- a
- x
- temp
- value1

Meaningful names improve readability and maintenance.

---

# 7. Variable Declaration

Variables must be declared before use.

A declaration defines:

- The variable's name
- The data type (explicitly or automatically)
- Optionally, its initial value

Go provides multiple ways to declare variables depending on the situation.

---

# 8. Data Types

Every variable stores a specific type of information.

## Integer

Stores whole numbers.

Examples:

- 10
- 100
- -50

---

## Floating Point

Stores decimal numbers.

Examples:

- 12.5
- 99.99
- -8.25

---

## String

Stores text.

Examples:

- Hello
- Go Language
- Software Engineer

---

## Boolean

Stores logical values.

Possible values:

- true
- false

---

## Rune

Represents a single Unicode character.

---

## Byte

Represents one byte of binary data.

---

# Data Type Summary

| Data Type | Description |
|------------|-------------|
| int | Whole numbers |
| int8/int16/int32/int64 | Signed integers |
| uint | Unsigned integers |
| float32 | Single precision decimal |
| float64 | Double precision decimal |
| string | Text |
| bool | True or False |
| rune | Unicode character |
| byte | Binary data |

---

# 9. Zero Values

If a variable is declared without assigning a value, Go automatically provides a default value.

These are called **zero values**.

| Type | Zero Value |
|------|------------|
| int | 0 |
| float | 0.0 |
| string | "" (empty string) |
| bool | false |
| pointer | nil |

Zero values help prevent undefined behaviour.

---

# 10. Type Inference

Go can automatically determine a variable's data type based on the assigned value.

This feature is called **Type Inference**.

Benefits:

- Less typing
- Cleaner code
- Improved readability
- Reduced redundancy

---

# 11. Short Variable Declaration (`:=`)

Go provides a shorthand syntax for creating variables inside functions.

Advantages:

- Faster to write
- Easier to read
- Automatically infers data type
- Commonly used in Go projects

Limitations:

- Can only be used inside functions.
- Cannot be used for package-level variables.

---

# 12. Multiple Variable Declaration

Go allows several variables to be declared together.

Benefits:

- Cleaner code
- Better organisation
- Less repetition
- Easier maintenance

---

# 13. Constants

A **constant** is a value that cannot change after it has been defined.

Typical examples:

- Mathematical constants
- Tax rates
- Company names
- Country codes
- API version numbers

---

# Variables vs Constants

| Variable | Constant |
|------------|------------|
| Value can change | Value cannot change |
| Used for dynamic data | Used for fixed data |
| Stored in memory | May be optimised by the compiler |

---

# 14. Variable Scope

Scope defines where a variable can be accessed.

There are two primary scopes.

---

## Local Scope

A local variable exists only inside the function or block where it was created.

Advantages:

- Better memory management
- Easier debugging
- Improved security
- Less risk of accidental modification

---

## Global Scope

A global variable exists throughout the package.

Advantages:

- Shared by multiple functions

Disadvantages:

- Harder to maintain
- Increased coupling
- Greater chance of bugs

---

# 15. Global vs Local Variables

| Global Variables | Local Variables |
|-----------------|----------------|
| Accessible throughout the package | Accessible only within the function |
| Longer lifetime | Shorter lifetime |
| Uses more memory | Uses less memory |
| Shared by functions | Private to a function |

---

# 16. Variable Shadowing

Variable shadowing occurs when a local variable has the same name as a global variable.

The local variable temporarily hides the global variable within its scope.

Although allowed, excessive shadowing can reduce code readability.

---

# 17. Variable Lifetime

The lifetime of a variable is the period during which it exists in memory.

### Local Variables

- Created when a function starts.
- Destroyed when the function finishes.

### Global Variables

- Created when the program starts.
- Destroyed when the program exits.

---

# 18. Type Conversion

Sometimes different data types must be converted before they can work together.

Common conversions include:

- Integer to Float
- Float to Integer
- Integer to String
- String to Integer

Go requires explicit type conversion to avoid accidental data loss.

---

# 19. Mutable vs Immutable

## Mutable

Variables are mutable.

Their values can change during program execution.

---

## Immutable

Constants are immutable.

Their values remain fixed throughout the program.

---

# 20. Best Practices

- Use meaningful variable names.
- Keep variable scope as small as possible.
- Prefer local variables over global variables.
- Use constants for values that never change.
- Follow Go naming conventions.
- Remove unused variables.
- Choose the correct data type.
- Keep code simple and readable.

---

# 21. Common Mistakes

- Using meaningless variable names.
- Creating unnecessary global variables.
- Choosing incorrect data types.
- Declaring unused variables.
- Confusing constants with variables.
- Excessive variable shadowing.
- Poor naming conventions.

---

# 22. Advantages of Variables

- Store information efficiently.
- Make programs dynamic.
- Enable calculations.
- Support user interaction.
- Improve flexibility.
- Reduce repeated values.
- Simplify program logic.
- Improve maintainability.

---

# 23. Disadvantages

- Poor naming reduces readability.
- Incorrect data types can cause bugs.
- Too many global variables increase complexity.
- Poor scope management can lead to maintenance problems.

---

# 24. Interview Questions and Answers

### What is a variable?

A variable is a named memory location used to store data during program execution.

---

### Why are variables important?

Variables allow programs to store, modify, process, and retrieve data efficiently.

---

### What is a data type?

A data type defines the kind of data a variable can store.

---

### What is type inference?

Type inference is Go's ability to automatically determine the data type based on the assigned value.

---

### What are zero values?

Zero values are the default values automatically assigned to uninitialised variables.

---

### What is variable scope?

Scope defines where a variable can be accessed within a program.

---

### What is the difference between global and local variables?

Global variables are accessible throughout the package, while local variables are accessible only within the function where they are declared.

---

### What is variable shadowing?

Variable shadowing occurs when a local variable hides another variable with the same name from an outer scope.

---

### What is a constant?

A constant is a fixed value that cannot be changed after declaration.

---

### Why should meaningful variable names be used?

Meaningful names improve readability, maintainability, debugging, and teamwork.

---

# 25. Quick Revision

## Variable

- Stores data
- Has a name
- Has a data type
- Has a value
- Occupies memory

---

## Main Data Types

- Integer
- Float
- String
- Boolean
- Rune
- Byte

---

## Zero Values

- Integer → 0
- Float → 0.0
- String → Empty string
- Boolean → false
- Pointer → nil

---

## Scope

- Local
- Global

---

## Important Concepts

- Variable
- Data Type
- Memory
- Zero Value
- Type Inference
- Constants
- Scope
- Lifetime
- Type Conversion
- Shadowing

---

# 26. Summary

Variables are the foundation of every Go program. They allow applications to store and manipulate data efficiently. A strong understanding of variables—including data types, naming conventions, memory, scope, zero values, type inference, constants, and type conversion—is essential before learning advanced Go topics such as functions, arrays, slices, maps, structs, interfaces, pointers, goroutines, and channels.

Mastering variables provides the foundation for writing clean, efficient, and maintainable Go applications.