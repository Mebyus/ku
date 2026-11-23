package typk

// Kind indicates type kind.
type Kind uint8

const (
	// Invalid type. Used in place of type specifier parsing errors
	// or failed lookups during typing phase.
	Invalid Kind = iota

	// Void type has no size or properties. It is formed by language
	// constructs such as:
	//
	//	()        // empty tuple
	//	struct {} // empty struct
	//	[0]int    // array with zero size
	//
	// There is always only one void type.
	Void

	// Static type for "nil" literal.
	// Nil

	// Type for any integers (literals, constants and expressions)
	// excluding custom integer types.
	//
	// Flags specify whether this integer type has specified storage
	// size, is signed or unsigned, static or runtime type.
	//
	// Types with fixed bit size which can hold unsigned integers:
	//
	//	u8, u16, u32, u64, u128, uint
	//
	// Types with fixed bit size which can hold signed integers:
	//
	//	s8, s16, s32, s64, s128, sint
	//
	// Static integer type of arbitrary size is specified as:
	//
	//	<int>
	//
	// And this static type has size set to 0.
	Integer

	// Builtin type which can hold fixed number of bytes. Inner structure
	// of this type is identical to bytes span []u8. The difference
	// between these two types is logical, in most cases strings should
	// hold utf-8 encoded text opposed to arbitrary byte sequence in
	// span of bytes. However this is not a rule and not enforced by the
	// language in any way. Strings and spans of bytes can be cast between
	// each other freely with no runtime overhead.
	//
	// Type for any strings (literals, constants and exressions).
	//
	// Static string type is specified as:
	//
	//	<str>
	//
	// And this static type has size set to 0.
	String

	// Builtin type which can hold one of two mutually exclusive values:
	//
	//	- true
	//	- false
	//
	// This type is not a flavor of any integer type. Furthermore boolean
	// flavors cannot be cast into integer flavors via cast operation.
	//
	// Type for any boolean values (literals, constants and exressions).
	//
	// Flags specify whether this boolean type is static or runtime type.
	//
	// Static boolean type is specified as:
	//
	//	<bool>
	//
	// And this static type has size set to 0.
	Boolean

	// Float

	Rune

	// VoidPointer
	// VoidRef

	// ErrId
	// Error

	// Types which are defined as continuous region of memory holding
	// fixed number of elements of another Type
	//
	//	[5]u64 - an array of five u64 numbers
	Array

	Span

	// CapBuf

	// Pointer to another Type. An example of such a Type could be *str
	// (pointer to a string)
	Pointer

	// Reference pointer to another Type. In Ku reference type is simply
	// a pointer type which cannot be nil.
	Ref

	// Pointer to continuous region of memory holding
	// variable number of elements of another type.
	//
	// Can have nil value.
	ArrayPointer

	// Non-nil pointer to continuous region of memory
	// holding variable number of elements of another type.
	ArrayRef

	// Types of symbols, created by importing other unit
	//
	//	import std {
	//		math -> "math"
	//	}
	//
	// Symbol math in the example above has Type with Kind = Import.
	// Import

	// Types which are defined by giving a new name to another type.
	//
	// Created via language construct:
	//
	//	type Name <OtherType>
	Custom

	// Enum

	Struct

	// Union

	// Tuple

	// Map
)

var text = [...]string{
	// empty: "<nil>",

	Void: "void",
	// Nil:     "nil",
	Integer: "int",
	String:  "str",
	Boolean: "bool",
	// Float:   "float",
	Rune: "rune",

	// ErrId: "errid",
	// Error: "error",

	Array: "array",
	Span:  "span",
	// Enum:   "enum",
	Custom: "custom",
	Struct: "struct",
	// Union:  "union",
	// Tuple:  "tuple",
	// Map:    "map",

	Ref:     "ref",
	Pointer: "pointer",
	// VoidPointer:  "void pointer",
	ArrayPointer: "array pointer",
	ArrayRef:     "array ref",

	// Import: "import",
}

func (k Kind) String() string {
	return text[k]
}
