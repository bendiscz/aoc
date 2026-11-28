package aoc

// SignedNumber is a constraint that permits any signed integer type.
type SignedNumber interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// UnsignedNumber is a constraint that permits any unsigned integer type.
type UnsignedNumber interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// IntegerNumber is a constraint that permits any integer type.
type IntegerNumber interface {
	SignedNumber | UnsignedNumber
}

// FloatNumber is a constraint that permits any floating-point type.
type FloatNumber interface {
	~float32 | ~float64
}

// ComplexNumber is a constraint that permits any complex numeric type.
type ComplexNumber interface {
	~complex64 | ~complex128
}
