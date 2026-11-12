package graal

// Operand emission stops its surrounding operation after a return, raise,
// break or continue. Expression/statement boundaries consume this private
// notification; it is never a source error or a generated runtime exception.
type operandTransfer struct{}

func (operandTransfer) Error() string { return "operand transferred control" }

var transferredOperand error = operandTransfer{}
