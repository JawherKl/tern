<p align="center">
  <img 
    alt="golang-tern-expression logo" 
    src="assets/golang-tern-logo.jpeg" 
    style="max-height: 500px; width: auto; max-width: 100%;" 
  />
</p>
<h3 align="center">golang-tern-expression</h3>
<p align="center">simple tern expression <code>condition ? expression 1 : expression 2</code> in golang</p>

---

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/JawherKl/tern/release.yml?branch=main&label=BUILD)](https://github.com/JawherKl/tern/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/JawherKl/tern)](https://pkg.go.dev/github.com/JawherKl/tern)
[![Coverage Status](https://coveralls.io/repos/github/JawherKl/tern/badge.svg?branch=main)](https://coveralls.io/github/JawherKl/tern?branch=main)
![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2C%201.23-lightgrey.svg)
[![GitHub Release](https://img.shields.io/github/release/JawherKl/tern.svg)](https://github.com/JawherKl/tern/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/JawherKl/tern)](https://goreportcard.com/report/github.com/JawherKl/tern)

# tern

Lightweight and adaptable Go package for streamlined condition-based logic with elegant tern expressions.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)
<!-- TEMPLATE (EN) END: LANGUAGE NAVIGATION -->

## Main Features

🎯 **Generic Tern Operations**: Type-safe condition-based expressions with comprehensive generic support  
⚡ **Deferred Evaluation**: Deferred execution with function-based parameters to optimize performance  
🔄 **Adaptable Conditions**: Support for both boolean and function-based condition-based evaluation  
🌍 **Zero-Value Handling**: Auto zero-value fallbacks and dedicated zero-value comparison utilities  
📋 **Multiple Evaluation Modes**: Direct values, functions, and zero-value aware operations

## Installation

```bash
go get github.com/JawherKl/tern
```

## Quick Start

### Basic Tern Operations

This example demonstrates the core tern expression features with different evaluation modes.

```go
package main

import (
	"fmt"
	"github.com/JawherKl/tern"
)

func main() {
	// Basic condition-based selection
	result := tern.BVV(true, "Option A", "Option B")
	fmt.Println(result) // Output: Option A

	// Deferred execution for fallback value
	result = tern.BVF(false, "Default", func() string { return "Computed Fallback" })
	fmt.Println(result) // Output: Computed Fallback

	// Handling zero values as fallback
	result = tern.BV(false, "Fallback")
	fmt.Println(result) // Output: (blank string)
}
```

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Zero-Value Comparison

The `zerotern` subpackage provides utilities for zero-value aware condition-based logic.

```go
package main

import (
	"fmt"
	"github.com/JawherKl/tern/zerotern"
)

func main() {
	// Direct zero-value comparison
	result := zerotern.VV("non-zero", "fallback")
	fmt.Println(result) // Output: non-zero

	// Function-based fallback for zero values
	result = zerotern.VF("", func() string { return "fallback func" })
	fmt.Println(result) // Output: fallback func
}
```

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

### Safe Slice Access

Safely access slice elements without risking a panic.

```go
package main

import (
	"fmt"
	"github.com/JawherKl/tern/slicetern"
)

func main() {
	slice := []string{"a", "b", "c"}

	// Get the first element
	first := slicetern.V0(slice)
	fmt.Println(first) // Output: a

	// Get an element by index
	second := slicetern.VX(slice, 1)
	fmt.Println(second) // Output: b

	// Access an out-of-bounds index safely
	safeAccess := slicetern.VX(slice, 5)
	fmt.Println(safeAccess) // Output: (blank string)

	// Access an empty slice safely
	emptySlice := []int{}
	safeFirst := slicetern.V0(emptySlice)
	fmt.Println(safeFirst) // Output: 0
}
```

⬆️ **Source:** [Source](internal/demos/demo4x/main.go)

## Function Overview

The `tern` package provides comprehensive condition-based evaluation functions:

### Core Tern Functions

| **Function** | **Condition Type** | **Main Value**           | **Fallback Value**       |
|--------------|--------------------|--------------------------|--------------------------|
| `BVV`        | `bool`             | Direct value             | Direct value             |
| `BVF`        | `bool`             | Direct value             | Function returning value |
| `BFV`        | `bool`             | Function returning value | Direct value             |
| `BFF`        | `bool`             | Function returning value | Function returning value |
| `FVV`        | `func() bool`      | Direct value             | Direct value             |
| `FVF`        | `func() bool`      | Direct value             | Function returning value |
| `FFV`        | `func() bool`      | Function returning value | Direct value             |
| `FFF`        | `func() bool`      | Function returning value | Function returning value |

### Zero-Value Fallback Functions

| **Function** | **Condition Type** | **Main Value**           | **Fallback Value**     |
|--------------|--------------------|--------------------------|------------------------|
| `BV`         | `bool`             | Direct value             | Zero value of type `T` |
| `BF`         | `bool`             | Function returning value | Zero value of type `T` |
| `FV`         | `func() bool`      | Direct value             | Zero value of type `T` |
| `FF`         | `func() bool`      | Function returning value | Zero value of type `T` |

### Slice Accessor Functions (`slicetern`)

Functions for safe access to slice elements.

| **Function** | **Description**                                                                |
|--------------|--------------------------------------------------------------------------------|
| `V0`         | Returns the first element of a slice, or the zero value if the slice is blank. |
| `VX`         | Returns the element at a given index, or the zero value if out of bounds.      |

## Advanced Usage

### Deferred Evaluation Benefits

**Performance optimization through deferred execution:**

```go
func expensiveComputation() string {
	fmt.Println("Computing...")
	return "Complex Result"
}

result := tern.BVF(false, "Default", expensiveComputation)
// Output: Default (expensiveComputation is not executed)
```

### Working with Zero Values

**Get zero value for all generic types:**

```go
fmt.Println(tern.Zero[int]()) // Output: 0
fmt.Println(tern.Zero[string]()) // Output: (blank string)
```

### Zero-Value Comparison Package (`zerotern`)

The `zerotern` subpackage provides dedicated utilities for zero-value aware operations:

| **Function** | **Comparison Type** | **Main Value**           | **Fallback Value**       |
|--------------|---------------------|--------------------------|--------------------------|
| `VV`         | Direct comparison   | Direct value             | Direct value             |
| `VF`         | Direct comparison   | Direct value             | Function returning value |
| `FV`         | Function comparison | Function returning value | Direct value             |
| `FF`         | Function comparison | Function returning value | Function returning value |

### Ref Utilities (`zerotern`)

| **Function** | **Ref Handling**    | **Fallback Value**       |
|--------------|---------------------|--------------------------|
| `SetPV`      | Ref to direct value | Direct value             |
| `SetPF`      | Ref to direct value | Function returning value |

#### Example: Ref Operations

**Set ref values with zero-value awareness:**

```go
package main

import (
	"fmt"
	"github.com/JawherKl/tern/zerotern"
)

func main() {
	var value int
	zerotern.SetPV(&value, 42)
	fmt.Println(value) // Output: 42

	value = 7
	zerotern.SetPF(&value, func() int { return 99 })
	fmt.Println(value) // Output: 7 (not changed since now non-zero)
}
```

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

## What makes `tern` unique?

1. **Enhanced Code clearness**: Simplifies condition-based logic with concise expressions
2. **Performance Optimization**: Deferred evaluation avoids needless computations
3. **Type Protection**: Leverages Go's generics for maximum adaptiveness and robustness
4. **Comprehensive Coverage**: Supports various condition-based scenarios including zero-value handling
5. **Simple Integration**: Drop-in replacement for complex if-else chains

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes with comprehensive tests
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`) ensuring backward compatible code
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) END: STANDARD PROJECT FOOTER -->

---

## Star History

<a href="https://www.star-history.com/?repos=jawherkl%2Ftern&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=jawherkl/tern&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=jawherkl/tern&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=jawherkl/tern&type=date&legend=top-left" />
 </picture>
</a>
