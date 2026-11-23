package ast

import (
	"github.com/mebyus/ku/internal/fbuf"
	"github.com/mebyus/ku/internal/ku/sx"
)

// Unit represents a unit control block inside text.
// It controls unit build process.
//
// Formal definition:
//
//	Unit -> "#unit" [ Name ] [ Block ]
//	Name -> word
type Unit struct {
	Body Block

	// can be empty if skipped
	Name string

	// Name (if present) or "#unit" pin.
	Pin sx.Pin
}

func (u *Unit) Format(buf *fbuf.Buffer) {

}
