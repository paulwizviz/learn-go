# Basic Types

This section covers the fundamentals of Go's basic types, detailing how each type behaves through notes and examples. All examples have been validated against the Go version specified in [go.mod](./go.mod).

* [Array](#array)
* [Bitwise Operators](#bitwise-operators)
* [Byte](#byte)
* [Float](#float)
* [Function](#function)
* [Integer](#integer)
* [Maps](#map)
* [Octal](#octal)
* [Hexadecimal](#hexadecimal)
* [Rune](#rune)
* [Slice](#slice)
* [String](#string)

## Array

An **array** is a fixed-size container in which every element must share the same single type. Its fixed length is its defining characteristic. Examples are documented in the [working example](./array_test.go).

## Binary

Go supports a base-2 representation for integers. To define a **binary** integer using only ones and zeros, the literal requires a `0b` or `0B` prefix, which signals the compiler to interpret the number as binary. Further details are available in the [working examples](./binary_test.go).

## Bitwise Operators

For low-level **bitwise operations** that manipulate the individual bits of an integer, Go provides the following set of operators:

* AND `&`
* OR `|`
* XOR `^`
* AND NOT `&^`
* Left shift `<<`
* Right shift `>>`

Usage is documented in the [working examples](./bitops_test.go). The [Bitwise operators cheat sheet](https://yourbasic.org/golang/bitwise-operator-cheat-sheet/) also serves as a useful external resource for further reading.

## Byte

Rather than being a distinct type, `byte` is an alias for `uint8`. It represents an 8-bit unsigned integer and is well suited for handling raw binary data. Usage is demonstrated in the [working example](./byte_test.go).

## Float

For **floating-point** numbers (non-integer values), Go provides two main types: `float32` and `float64`. `float64` is the default and most commonly used type unless memory conservation is a specific requirement. Float literals support decimal points as well as `e` or `E` for exponent notation. Examples are documented in the [working example](./float_test.go).

## Function

Functions in Go are first-class citizens, meaning they can be treated like any other value—assigned to variables, passed as arguments to other functions, or returned from them. This flexibility is a cornerstone of Go's design, enabling patterns such as higher-order functions.

Examples are documented in the [working example](./funcs_test.go).

## Integer

**Integers** represent whole numbers, with literals written as a sequence of digits such as `123`.

Go offers precise control over an integer's size and range, providing types for 8, 16, 32, and 64-bit values. Each size comes in two distinct flavours: `signed` for numbers that can be positive or negative, and `unsigned` for numbers that are strictly non-negative:

* **8-bit:**  `int8` or `uint8`
* **16-bit:** `int16` or `uint16`
* **32-bit:** `int32` or `uint32`
* **64-bit:** `int64` or `uint64`

Examples are provided in the [working examples](./integer_test.go).

## Map

The **map** type is a versatile structure for managing key-value data. It is an unordered collection in which each element is accessed via a unique key. The keys belong to one type, while the elements (or values) belong to another. An uninitialised map holds a `nil` value, making it essential to initialise it before use. Examples are provided in the [working examples](./maps_test.go).

Further resources:

* [Inspecting the map header in Golang](https://www.youtube.com/watch?v=fe_omYMdnKY)
* [Internals of Maps in Golang](https://www.youtube.com/watch?v=ACQs6mdylxo)
* [Maps in Golang | Intermediate level](https://www.youtube.com/watch?v=1LnzCtcfsFc)

## Octal

**Octal** numbers use a base-8 representation. An octal literal can be prefixed with `0o` or `0O`. A legacy prefix is a single `0`, which can be a source of confusion. Although supported, octal literals are less common in modern Go code than hexadecimal or binary representations. Examples are provided in the [working examples](./octal_test.go).

## Hexadecimal

**Hexadecimal** numbers provide a base-16 representation for both integers and floats. This representation is particularly useful when working with bitmasks or other low-level data, where base-16 is standard.

Both forms are documented in the [working examples](./hex_test.go).

### Hexadecimal Integers

For integers, the literal format requires a `0x` or `0X` prefix followed by hexadecimal digits (`0-9`, `a-f`).

### Hexadecimal Floats

For floats, the structure adheres to the IEEE 754-2008 standard. A literal requires three parts:

1. A `0x` or `0X` prefix.
2. A mantissa (the number's significant digits).
3. A mandatory exponent, prefixed with `p` or `P`, which scales the mantissa by a power of 2.

## Rune

A `rune` represents a single character or, more precisely, a Unicode code point. The `rune` type is an alias for `int32`. A rune literal is written in single quotes, such as `'x'`. Various ways of expressing runes, including special characters, are shown in the [working example](./rune_test.go).

## Slice

A `slice` is a more flexible counterpart to an array. The official Go documentation describes it as a "descriptor for a contiguous segment of an underlying array", making it a lightweight structure that references a portion of an underlying array. Examples are provided in the [working example](./slice_test.go).

* References
  * [Go Class: 10 Slices in details](https://www.youtube.com/watch?v=pHl9r3B2DFI)
  * [Memory layout and mechanics of arrays and slices | Golang | intermediate level](https://www.youtube.com/watch?v=RVTfPy_NELc)

## String

In Go, a `string` is an immutable slice of bytes. Strings are read-only, and indexing a string accesses individual bytes rather than characters. String literals can be written in two forms: interpreted (double quotes) and raw (backticks). Examples are documented in the [working example](./string_test.go).

* References
  * [Strings, Bytes and Runes | Golang | intermediate level](https://www.youtube.com/watch?v=fVbI_3v0Zys&list=PLSozy2hb5kKPpIJnpZ2sSMfjVjP0tyJYG&index=2)
  * [Strings, Bytes and Runes | Golang | intermediate level](https://www.youtube.com/watch?v=pHl9r3B2DFI)
