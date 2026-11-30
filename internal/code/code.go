// Package code defines रत्न bytecode: one byte of opcode, then operands of a
// fixed width (Chapter 2 of "Writing A Compiler In Go").
//
//	OpConstant 0002      →  0x00 0x00 0x02
//	opcode    operand (2 bytes, big-endian)
package code

import (
	"encoding/binary"
	"fmt"
	"strings"
)

type Instructions []byte

type Opcode byte

const (
	OpConstant Opcode = iota // [const]        push constants[const]
	OpNil                    //                push खाली
	OpTrue                   //                push सही
	OpFalse                  //                push गलत
	OpPop                    //                drop the top value
	OpDup                    //                push the top value again
	OpDup2                   //                a b → a b a b

	// arithmetic and comparison: pop two, push one
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
	OpEqual
	OpNotEqual
	OpLess
	OpGreater
	OpLessEqual
	OpGreaterEqual
	OpRange // १..५

	OpMinus // -x
	OpNot   // ! x, होइन x

	// jumps: operand is the absolute target position
	OpJump           // [pos]
	OpJumpNotTruthy  // [pos]  pop; jump if गलत/खाली
	OpJumpFalsyKeep  // [pos]  "र":  if the top is falsy, keep it and jump; else pop it
	OpJumpTruthyKeep // [pos]  "वा": if the top is truthy, keep it and jump; else pop it

	// names
	OpGetGlobal   // [global]
	OpGetGlobalOr // [global, builtin]  like OpGetGlobal, but falls back to a builtin of the same name
	OpGetSoft     // [kind, index, builtin+1]  for x.नाम: like the gets below, but "not found" pushes Go nil, not an error (kind: 0 global, 1 local, 2 cell, 3 free)
	OpSetGlobal   // [global]  pop into the global
	OpGetLocal    // [local]
	OpGetLocalOr  // [local, kind, index]  a local not set yet falls back to the global (kind 1) or builtin (kind 2) of the same name
	OpSetLocal    // [local]
	OpGetCell     // [local]   read a local that a closure shares (it lives in a Cell)
	OpSetCell     // [local]
	OpLoadCell    // [local]   push the Cell itself, to hand it to a new closure
	OpNewCell     // [local]   start a shared local as an empty Cell
	OpBoxLocal    // [local]   wrap a shared parameter's value in a Cell
	OpGetFree     // [free]    read a variable from an outer function (through its Cell)
	OpSetFree     // [free]
	OpLoadFree    // [free]    push the Cell itself
	OpGetBuiltin  // [builtin]

	OpArray    // [n]   pop n values, push a सूची
	OpHash     // [n]   pop n key/value pairs, push a शब्दकोश
	OpIndex    //       a[i]
	OpSetIndex //       container index value → value
	OpInterp   // [n]   pop n parts, push them joined as text ("#{...}")

	OpCall        // [argc]
	OpMethod      // [name, argc, parens]  stack: fn recv args...  (x.नाम or x.नाम(...))
	OpReturnValue //                       return the top value
	OpClosure     // [fn const, free count]

	OpIterStart // turn the collection on top into a "हरेक" iterator
	OpIterNext  // [done, two]  push the next item (and its position/value if two == 1), or jump to done
	OpError     // [kind]  stop with an error: 0 = रोक outside a loop, 1 = अर्को outside a loop
)

type Definition struct {
	Name          string
	OperandWidths []int
}

var definitions = map[Opcode]*Definition{
	OpConstant: {"OpConstant", []int{2}},
	OpNil:      {"OpNil", nil},
	OpTrue:     {"OpTrue", nil},
	OpFalse:    {"OpFalse", nil},
	OpPop:      {"OpPop", nil},
	OpDup:      {"OpDup", nil},
	OpDup2:     {"OpDup2", nil},

	OpAdd:          {"OpAdd", nil},
	OpSub:          {"OpSub", nil},
	OpMul:          {"OpMul", nil},
	OpDiv:          {"OpDiv", nil},
	OpMod:          {"OpMod", nil},
	OpEqual:        {"OpEqual", nil},
	OpNotEqual:     {"OpNotEqual", nil},
	OpLess:         {"OpLess", nil},
	OpGreater:      {"OpGreater", nil},
	OpLessEqual:    {"OpLessEqual", nil},
	OpGreaterEqual: {"OpGreaterEqual", nil},
	OpRange:        {"OpRange", nil},
	OpMinus:        {"OpMinus", nil},
	OpNot:          {"OpNot", nil},

	OpJump:           {"OpJump", []int{2}},
	OpJumpNotTruthy:  {"OpJumpNotTruthy", []int{2}},
	OpJumpFalsyKeep:  {"OpJumpFalsyKeep", []int{2}},
	OpJumpTruthyKeep: {"OpJumpTruthyKeep", []int{2}},

	OpGetGlobal:   {"OpGetGlobal", []int{2}},
	OpGetGlobalOr: {"OpGetGlobalOr", []int{2, 1}},
	OpGetSoft:     {"OpGetSoft", []int{1, 2, 1}},
	OpSetGlobal:   {"OpSetGlobal", []int{2}},
	OpGetLocal:    {"OpGetLocal", []int{1}},
	OpGetLocalOr:  {"OpGetLocalOr", []int{1, 1, 2}},
	OpSetLocal:    {"OpSetLocal", []int{1}},
	OpGetCell:     {"OpGetCell", []int{1}},
	OpSetCell:     {"OpSetCell", []int{1}},
	OpLoadCell:    {"OpLoadCell", []int{1}},
	OpNewCell:     {"OpNewCell", []int{1}},
	OpBoxLocal:    {"OpBoxLocal", []int{1}},
	OpGetFree:     {"OpGetFree", []int{1}},
	OpSetFree:     {"OpSetFree", []int{1}},
	OpLoadFree:    {"OpLoadFree", []int{1}},
	OpGetBuiltin:  {"OpGetBuiltin", []int{1}},

	OpArray:    {"OpArray", []int{2}},
	OpHash:     {"OpHash", []int{2}},
	OpIndex:    {"OpIndex", nil},
	OpSetIndex: {"OpSetIndex", nil},
	OpInterp:   {"OpInterp", []int{2}},

	OpCall:        {"OpCall", []int{1}},
	OpMethod:      {"OpMethod", []int{2, 1, 1}},
	OpReturnValue: {"OpReturnValue", nil},
	OpClosure:     {"OpClosure", []int{2, 1}},

	OpIterStart: {"OpIterStart", nil},
	OpIterNext:  {"OpIterNext", []int{2, 1}},
	OpError:     {"OpError", []int{1}},
}

func Lookup(op byte) (*Definition, error) {
	def, ok := definitions[Opcode(op)]
	if !ok {
		return nil, fmt.Errorf("opcode %d undefined", op)
	}
	return def, nil
}

// Make encodes one instruction.
func Make(op Opcode, operands ...int) []byte {
	def, ok := definitions[op]
	if !ok {
		return []byte{}
	}
	length := 1
	for _, w := range def.OperandWidths {
		length += w
	}
	ins := make([]byte, length)
	ins[0] = byte(op)
	offset := 1
	for i, o := range operands {
		switch def.OperandWidths[i] {
		case 2:
			binary.BigEndian.PutUint16(ins[offset:], uint16(o))
		case 1:
			ins[offset] = byte(o)
		}
		offset += def.OperandWidths[i]
	}
	return ins
}

// ReadOperands decodes the operands that follow an opcode.
func ReadOperands(def *Definition, ins Instructions) ([]int, int) {
	operands := make([]int, len(def.OperandWidths))
	offset := 0
	for i, w := range def.OperandWidths {
		switch w {
		case 2:
			operands[i] = int(ReadUint16(ins[offset:]))
		case 1:
			operands[i] = int(ins[offset])
		}
		offset += w
	}
	return operands, offset
}

func ReadUint16(ins Instructions) uint16 { return binary.BigEndian.Uint16(ins) }

// String disassembles: one instruction per line, with its byte position.
//
//	0000 OpConstant 0
//	0003 OpConstant 1
//	0006 OpAdd
func (ins Instructions) String() string {
	var out strings.Builder
	for i := 0; i < len(ins); {
		def, err := Lookup(ins[i])
		if err != nil {
			fmt.Fprintf(&out, "ERROR: %s\n", err)
			i++
			continue
		}
		operands, read := ReadOperands(def, ins[i+1:])
		fmt.Fprintf(&out, "%04d %s", i, def.Name)
		for _, o := range operands {
			fmt.Fprintf(&out, " %d", o)
		}
		out.WriteString("\n")
		i += 1 + read
	}
	return out.String()
}
