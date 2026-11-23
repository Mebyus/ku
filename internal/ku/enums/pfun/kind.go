package pfun

// Kind indicates builtin generic/polymorphic function kind.
type Kind uint32

const (
	Abs Kind = iota

	// Min function.
	Min

	// Max function.
	Max

	Clamp

	// Copy function.
	Copy

	// Reverse copy function.
	RevCopy

	// Clear function.
	Clear
)
