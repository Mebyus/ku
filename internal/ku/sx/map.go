package sx

// EncodeMap encode source text line map in binary format.
//
// Encoding scheme from top perspective:
//
//  1. List of text groups
//  2. Texts offset map
//  3. Encoded text linetab diffs
//
// All integer values are encoded according to vint scheme,
// meaning that integer can be encoded in varying number of bytes
// dependant on its value. High bit in each vint encoded byte
// determines whether this is a final byte or not:
//
//	0 - means final
//	1 - means at least one more byte of vint is expected
//
// In each vint encoded byte 7 low bits represent part
// of integer value in little endian order.
//
// Scheme of list of text groups:
//
//   - group_num - vint - total number of text groups
//   - group_num * text_group - text groups in list
//
// Text group scheme:
//
//   - label prefix string length - vint
//   - label prefix string raw bytes
//   - text_num - vint - number of texts in group
//   - text_num * text_info
//
// Text info scheme:
func (p *Pool) EncodeMap() []byte {
	return nil
}
