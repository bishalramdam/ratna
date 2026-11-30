package code

import "testing"

func TestMakeAndRead(t *testing.T) {
	tests := []struct {
		op       Opcode
		operands []int
		want     []byte
	}{
		{OpConstant, []int{65534}, []byte{byte(OpConstant), 255, 254}},
		{OpAdd, nil, []byte{byte(OpAdd)}},
		{OpGetLocal, []int{255}, []byte{byte(OpGetLocal), 255}},
		{OpClosure, []int{65534, 255}, []byte{byte(OpClosure), 255, 254, 255}},
		{OpMethod, []int{3, 2, 1}, []byte{byte(OpMethod), 0, 3, 2, 1}},
	}
	for _, tt := range tests {
		ins := Make(tt.op, tt.operands...)
		if string(ins) != string(tt.want) {
			t.Errorf("Make(%d, %v) = %v, want %v", tt.op, tt.operands, ins, tt.want)
			continue
		}
		def, _ := Lookup(byte(tt.op))
		got, n := ReadOperands(def, ins[1:])
		if n != len(tt.want)-1 {
			t.Errorf("%s: read %d bytes, want %d", def.Name, n, len(tt.want)-1)
		}
		for i := range tt.operands {
			if got[i] != tt.operands[i] {
				t.Errorf("%s: operand %d = %d, want %d", def.Name, i, got[i], tt.operands[i])
			}
		}
	}
}

func TestDisassemble(t *testing.T) {
	ins := Instructions{}
	for _, i := range [][]byte{Make(OpAdd), Make(OpGetLocal, 1), Make(OpConstant, 2), Make(OpClosure, 65535, 255)} {
		ins = append(ins, i...)
	}
	want := "0000 OpAdd\n0001 OpGetLocal 1\n0003 OpConstant 2\n0006 OpClosure 65535 255\n"
	if ins.String() != want {
		t.Errorf("got\n%s\nwant\n%s", ins, want)
	}
}

// Every opcode needs a definition, or the disassembler and the compiler
// would not know its operands.
func TestEveryOpcodeDefined(t *testing.T) {
	for op := OpConstant; op <= OpError; op++ {
		if _, err := Lookup(byte(op)); err != nil {
			t.Errorf("opcode %d has no definition", op)
		}
	}
}
