# Go-LINQ 🌀

A lightweight and generic implementation of LINQ-style methods for Go — including filtering, mapping, distinct selection, and more — written with Go generics.

---

## ✨ Overview

This project provides utility functions inspired by C# LINQ for working with slices in Go.  
The goal is to make data transformations and queries more expressive while keeping Go's idiomatic simplicity and type safety.

Supported methods:
- `Where` (Filter)
- `Select` (Map)
- `Any`
- `All`
- `Distinct`
- `Count`
- `OrderBy` (using `sort.Slice`)

All methods use Go 1.18+ **generics** to work with any comparable or arbitrary types.

---

## 🧩 Requirements

- **Go 1.18 or higher**
  (Generics are required for type parameters like `[T any]` and `[T comparable]`)

Check your version:
```bash
go version