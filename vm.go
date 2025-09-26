package main

const (
	// POP is used to discard the top value from the stack and decrement the stack pointer.
	POP Opcode = iota

	// PUSH1 is used to place 1 byte data onto the stack.
	PUSH1

	// PUSHB is used to place a 8 byte (a word) data onto the stack.
	PUSHB

	// LOAD is used to load 8 byte (word) data from memory into the stack at a specified offset.
	LOADB

	// ADD is used to add two operands.
	ADD

	// SUB subtracts the top value of the stack from the second top value of the stack.
	SUB

	// MUL multiplies the top two values on the stack.
	MUL

	//DIV divides the top value of the stack by the second top value of the stack, errors on division by zero.
	DIV

	// STORE1 stores an 1-byte  into memory at a specified offset, using the top  value of the stack as the offset and the second top value as the data to store.
	STORE1

	// STOREB stores an 8-byte (a word) into memory at a specified offset, using the top value of the stack as the offset and the second top value as the data to store.
	STOREB

	// RETURN is used to exit the execution and return a block of memory.
	// It pops the size and offset from the stack and returns the specified block from memory.
	RETURN
)

type VM struct {
}
