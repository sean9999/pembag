package pembag

type ComparableByteSlice []byte

func (a ComparableByteSlice) Compare(b ComparableByteSlice) int {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	if len(a) == 0 {
		return -1
	}
	if len(b) == 0 {
		return 1
	}
	for i, aByte := range a {
		if len(b) >= i {
			bByte := b[i]
			if aByte < bByte {
				return -1
			}
			if aByte > bByte {
				return 1
			}
		} else {
			return 1
		}
	}
	return 0
}

func (a ComparableByteSlice) Less(b ComparableByteSlice) bool {
	c := a.Compare(b)
	if c == -1 {
		return true
	}
	return false
}
