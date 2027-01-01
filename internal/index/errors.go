package index

import "errors"

// errCorruptFileTable is returned when a serialized artifact fails structural
// validation before decode — corrupt counts must never reach allocation.
var errCorruptFileTable = errors.New("corrupt index artifact: invalid structure")
