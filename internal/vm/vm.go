// Package vm runs रत्न bytecode on a stack machine ("Writing A Compiler In
// Go", chapters 2–9).
//
// The rules for values (what + means, how [ ] works, the builtins, the error
// messages) come from package core, the same rules the tree-walking evaluator
// uses. So both engines print the same output and the same errors.
package vm

import (
	"ratna/internal/code"
	"ratna/internal/compiler"
	"ratna/internal/core"
	"ratna/internal/object"
	"strings"
)

const initialStack = 1024

// Frame is one function call in progress.
type Frame struct {
	cl *object.Closure
	ip int // the next instruction to run
	bp int // where this call's locals start on the stack
}

// Error is a runtime error. Its message already says the line:
// "लाइन ३: शून्यले भाग गर्न मिल्दैन".
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

type VM struct {
	// main is the main program's module. Each closure points to its own
	// module (object.Module), which holds that module's globals and
	// constants; see internal/object/module.go.
	main *object.Module

	// The running function's module, copied here when the frame changes.
	// The hot instructions (OpGetGlobal, OpConstant ...) read these fields
	// directly, which is as fast as before modules existed.
	consts, globals []object.Object
	cur             *object.Module // the module consts and globals came from

	stack []object.Object
	sp    int // the next free slot; the top value is stack[sp-1]

	frames []Frame
	fi     int // number of frames in use
}

// iterator walks a "हरेक" loop. It sits on the stack while the loop runs.
type iterator struct {
	items []core.Pair
	next  int
}

func (*iterator) Type() string    { return "iterator" }
func (*iterator) Inspect() string { return "iterator" }

func New() *VM {
	return &VM{
		main:   &object.Module{},
		stack:  make([]object.Object, initialStack),
		frames: make([]Frame, core.MaxCallDepth+2),
	}
}

// Run executes compiled bytecode and returns the value of its last
// statement. Globals stay in the VM, so the REPL can call Run again.
func (vm *VM) Run(bc *compiler.Bytecode) (object.Object, error) {
	m := vm.main
	m.Constants = bc.Constants
	m.GlobalNames = bc.GlobalNames
	for len(m.Globals) < len(bc.GlobalNames) {
		m.Globals = append(m.Globals, nil)
	}
	vm.sp, vm.fi = 0, 0
	vm.cur = nil // Globals may have grown since the last Run: copy it again
	core.SetLibraryDepth(0)
	vm.pushFrame(&object.Closure{Fn: bc.Main, Mod: m}, 0)
	return vm.run(0)
}

// Main is the main program's module (its globals stay between REPL lines).
func (vm *VM) Main() *object.Module { return vm.main }

// Call runs a रत्न function from Go. Builtins like बदल and छान use it, so
// it has to start a nested run of the same VM.
func (vm *VM) Call(line int, fn object.Object, args []object.Object) object.Object {
	switch f := fn.(type) {
	case *object.Builtin:
		return f.Fn(vm, line, args...)
	case *object.Closure:
		// The nested run may switch to f's module. The caller keeps running
		// in its own module afterwards, so put that back when we return.
		cur, consts, globals, file := vm.cur, vm.consts, vm.globals, core.File
		inLib, libDepth := core.InLibrary, core.LibraryDepth()
		defer func() {
			vm.cur, vm.consts, vm.globals, core.File = cur, consts, globals, file
			core.InLibrary = inLib
			core.SetLibraryDepth(libDepth)
		}()
		base, sp := vm.fi, vm.sp
		vm.push(f)
		for _, a := range args {
			vm.push(a)
		}
		if err := vm.callClosure(f, len(args), line); err != nil {
			vm.fi, vm.sp = base, sp
			return err
		}
		v, err := vm.run(base)
		if err != nil {
			// Unwind to where we started, so the VM can be called again
			// (a web server keeps running after one request fails).
			vm.fi, vm.sp = base, sp
			return &object.Error{Message: err.Error()}
		}
		return v
	}
	return core.NotCallable(line, fn)
}

// Import runs ल्याउ. A builtin doesn't get a frame of its own, so the top
// frame is the code that called ल्याउ, and its module says where "./x.ra" is.
func (vm *VM) Import(line int, spec string) object.Object {
	m := vm.frames[vm.fi-1].cl.Mod
	if m.Importer == nil {
		return core.NoImporter(line)
	}
	return m.Importer.Import(line, m, spec)
}

// RunModule runs a module's top-level code (compiled into main, with m's
// constants and globals already set up). It is a nested call, like a
// builtin calling a function, so it works while another program is running.
func (vm *VM) RunModule(line int, m *object.Module, main *object.CompiledFunction) *object.Error {
	if e, ok := vm.Call(line, &object.Closure{Fn: main, Mod: m}, nil).(*object.Error); ok {
		return e
	}
	return nil
}

// ─── stack and frames ───────────────────────────────────────────────────────

func (vm *VM) push(o object.Object) {
	if vm.sp >= len(vm.stack) {
		vm.grow(vm.sp + 1)
	}
	vm.stack[vm.sp] = o
	vm.sp++
}

func (vm *VM) grow(need int) {
	n := 2 * len(vm.stack)
	for n < need {
		n *= 2
	}
	s := make([]object.Object, n)
	copy(s, vm.stack)
	vm.stack = s
}

func (vm *VM) pushFrame(cl *object.Closure, bp int) {
	vm.frames[vm.fi] = Frame{cl: cl, bp: bp}
	vm.fi++
}

// callClosure starts a call: the function and its arguments are on the
// stack. It checks the number of arguments and how deep the calls go, then
// makes room for the locals.
func (vm *VM) callClosure(cl *object.Closure, argc, line int) *object.Error {
	fn := cl.Fn
	if argc != fn.NumParams {
		return core.ArityError(line, fn.Name, fn.NumParams, argc)
	}
	if vm.fi > core.MaxCallDepth {
		return core.TooDeep(line)
	}
	// Into library code from your code: errors there point at this line.
	// (Comparing the module pointer first keeps ordinary calls fast.)
	if m := cl.Mod; m != vm.cur && m.Library && (vm.cur == nil || !vm.cur.Library) {
		core.EnterLibrary(line)
	}
	bp := vm.sp - argc
	top := bp + fn.NumLocals
	if top+256 > len(vm.stack) {
		vm.grow(top + 256)
	}
	for i := vm.sp; i < top; i++ {
		vm.stack[i] = nil // not set yet
	}
	vm.sp = top
	vm.pushFrame(cl, bp)
	return nil
}

func (vm *VM) err(e *object.Error) error { return &Error{Message: e.Message} }

// useModule makes m the module whose globals and constants the running code
// sees. A module's Globals never grows while code runs (only Run grows it,
// before it starts), so the copied slice stays valid.
//
// Calls almost always stay in the same module, so the copy is skipped then
// (a pointer compare instead of copying two slices on every call and return).
func (vm *VM) useModule(m *object.Module) {
	if m != vm.cur {
		vm.cur, vm.consts, vm.globals = m, m.Constants, m.Globals
		core.File = m.Name // errors from now on name this module's file
		core.InLibrary = m.Library
	}
}

// ─── the loop ───────────────────────────────────────────────────────────────

// run executes until the frame count drops back to stop, then returns the
// value that the last frame returned.
func (vm *VM) run(stop int) (object.Object, error) {
	fr := &vm.frames[vm.fi-1]
	ins := fr.cl.Fn.Instructions
	ip := fr.ip
	vm.useModule(fr.cl.Mod)

	// line gives the source line of the instruction that starts at pos.
	line := func(pos int) int { return fr.cl.Fn.Lines[pos] }

	for {
		pos := ip
		op := code.Opcode(ins[ip])
		ip++

		switch op {
		case code.OpConstant:
			vm.push(vm.consts[int(ins[ip])<<8|int(ins[ip+1])])
			ip += 2
		case code.OpNil:
			vm.push(core.NIL)
		case code.OpTrue:
			vm.push(core.TRUE)
		case code.OpFalse:
			vm.push(core.FALSE)
		case code.OpPop:
			vm.sp--
		case code.OpDup:
			vm.push(vm.stack[vm.sp-1])
		case code.OpDup2:
			a, b := vm.stack[vm.sp-2], vm.stack[vm.sp-1]
			vm.push(a)
			vm.push(b)

		case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv, code.OpMod,
			code.OpLess, code.OpGreater, code.OpLessEqual, code.OpGreaterEqual, code.OpRange:
			r := vm.stack[vm.sp-1]
			l := vm.stack[vm.sp-2]
			var res object.Object
			if li, ok := l.(*object.Integer); ok {
				if ri, ok := r.(*object.Integer); ok {
					res = intOp(op, li.Value, ri.Value)
				}
			}
			if res == nil {
				res = core.Infix(line(pos), opNames[op], l, r)
				if e, ok := res.(*object.Error); ok {
					return nil, vm.err(e)
				}
			}
			vm.sp--
			vm.stack[vm.sp-1] = res

		case code.OpEqual:
			vm.sp--
			vm.stack[vm.sp-1] = core.Bool(core.Equal(vm.stack[vm.sp-1], vm.stack[vm.sp]))
		case code.OpNotEqual:
			vm.sp--
			vm.stack[vm.sp-1] = core.Bool(!core.Equal(vm.stack[vm.sp-1], vm.stack[vm.sp]))

		case code.OpMinus:
			res := core.Prefix(line(pos), "-", vm.stack[vm.sp-1])
			if e, ok := res.(*object.Error); ok {
				return nil, vm.err(e)
			}
			vm.stack[vm.sp-1] = res
		case code.OpNot:
			vm.stack[vm.sp-1] = core.Bool(!object.Truthy(vm.stack[vm.sp-1]))

		case code.OpJump:
			ip = int(ins[ip])<<8 | int(ins[ip+1])
		case code.OpJumpNotTruthy:
			vm.sp--
			if object.Truthy(vm.stack[vm.sp]) {
				ip += 2
			} else {
				ip = int(ins[ip])<<8 | int(ins[ip+1])
			}
		case code.OpJumpFalsyKeep, code.OpJumpTruthyKeep:
			if object.Truthy(vm.stack[vm.sp-1]) == (op == code.OpJumpTruthyKeep) {
				ip = int(ins[ip])<<8 | int(ins[ip+1])
			} else {
				vm.sp--
				ip += 2
			}

		// ── names ──
		case code.OpGetGlobal:
			i := int(ins[ip])<<8 | int(ins[ip+1])
			ip += 2
			v := vm.globals[i]
			if v == nil {
				return nil, vm.err(core.NameNotFound(line(pos), fr.cl.Mod.GlobalNames[i]))
			}
			vm.push(v)
		case code.OpGetGlobalOr:
			i := int(ins[ip])<<8 | int(ins[ip+1])
			v := vm.globals[i]
			if v == nil {
				v = core.BuiltinList[int(ins[ip+2])]
			}
			ip += 3
			vm.push(v)
		case code.OpGetSoft:
			kind, i, b := ins[ip], int(ins[ip+1])<<8|int(ins[ip+2]), int(ins[ip+3])
			ip += 4
			var v object.Object
			switch kind {
			case 0:
				v = vm.globals[i]
			case 1:
				v = vm.stack[fr.bp+i]
			case 2:
				v = vm.stack[fr.bp+i].(*object.Cell).Value
			case 3:
				v = fr.cl.Free[i].Value
			}
			if v == nil && b > 0 {
				v = core.BuiltinList[b-1]
			}
			vm.push(v) // may be nil: OpMethod reports it only if it needs the function
		case code.OpSetGlobal:
			i := int(ins[ip])<<8 | int(ins[ip+1])
			ip += 2
			vm.sp--
			vm.globals[i] = vm.stack[vm.sp]
		case code.OpGetLocal:
			i := int(ins[ip])
			ip++
			v := vm.stack[fr.bp+i]
			if v == nil {
				return nil, vm.err(core.NameNotFound(line(pos), fr.cl.Fn.LocalNames[i]))
			}
			vm.push(v)
		case code.OpGetLocalOr:
			i := int(ins[ip])
			v := vm.stack[fr.bp+i]
			if v == nil {
				j := int(ins[ip+2])<<8 | int(ins[ip+3])
				if ins[ip+1] == 1 {
					v = vm.globals[j]
				} else {
					v = core.BuiltinList[j]
				}
				if v == nil {
					return nil, vm.err(core.NameNotFound(line(pos), fr.cl.Fn.LocalNames[i]))
				}
			}
			ip += 4
			vm.push(v)
		case code.OpSetLocal:
			i := int(ins[ip])
			ip++
			vm.sp--
			vm.stack[fr.bp+i] = vm.stack[vm.sp]
		case code.OpGetCell:
			i := int(ins[ip])
			ip++
			v := vm.stack[fr.bp+i].(*object.Cell).Value
			if v == nil {
				return nil, vm.err(core.NameNotFound(line(pos), fr.cl.Fn.LocalNames[i]))
			}
			vm.push(v)
		case code.OpSetCell:
			i := int(ins[ip])
			ip++
			vm.sp--
			vm.stack[fr.bp+i].(*object.Cell).Value = vm.stack[vm.sp]
		case code.OpLoadCell:
			vm.push(vm.stack[fr.bp+int(ins[ip])])
			ip++
		case code.OpNewCell:
			vm.stack[fr.bp+int(ins[ip])] = &object.Cell{}
			ip++
		case code.OpBoxLocal:
			i := fr.bp + int(ins[ip])
			ip++
			vm.stack[i] = &object.Cell{Value: vm.stack[i]}
		case code.OpGetFree:
			i := int(ins[ip])
			ip++
			v := fr.cl.Free[i].Value
			if v == nil {
				return nil, vm.err(core.NameNotFound(line(pos), fr.cl.Fn.FreeNames[i]))
			}
			vm.push(v)
		case code.OpSetFree:
			i := int(ins[ip])
			ip++
			vm.sp--
			fr.cl.Free[i].Value = vm.stack[vm.sp]
		case code.OpLoadFree:
			vm.push(fr.cl.Free[int(ins[ip])])
			ip++
		case code.OpGetBuiltin:
			vm.push(core.BuiltinList[int(ins[ip])])
			ip++

		// ── values ──
		case code.OpArray:
			n := int(ins[ip])<<8 | int(ins[ip+1])
			ip += 2
			elems := make([]object.Object, n)
			copy(elems, vm.stack[vm.sp-n:vm.sp])
			vm.sp -= n
			vm.push(&object.Array{Elements: elems})
		case code.OpHash:
			n := 2 * (int(ins[ip])<<8 | int(ins[ip+1]))
			ip += 2
			h := core.MakeHash(line(pos), vm.stack[vm.sp-n:vm.sp])
			if e, ok := h.(*object.Error); ok {
				return nil, vm.err(e)
			}
			vm.sp -= n
			vm.push(h)
		case code.OpIndex:
			res := core.Index(line(pos), vm.stack[vm.sp-2], vm.stack[vm.sp-1])
			if e, ok := res.(*object.Error); ok {
				return nil, vm.err(e)
			}
			vm.sp--
			vm.stack[vm.sp-1] = res
		case code.OpSetIndex:
			val := vm.stack[vm.sp-1]
			if e := core.SetIndex(line(pos), vm.stack[vm.sp-3], vm.stack[vm.sp-2], val); e != nil {
				return nil, vm.err(e)
			}
			vm.sp -= 2
			vm.stack[vm.sp-1] = val
		case code.OpInterp:
			n := int(ins[ip])<<8 | int(ins[ip+1])
			ip += 2
			var sb strings.Builder
			for _, p := range vm.stack[vm.sp-n : vm.sp] {
				sb.WriteString(object.Display(p))
			}
			vm.sp -= n
			vm.push(&object.String{Value: sb.String()})

		// ── calls ──
		case code.OpCall, code.OpMethod:
			var argc int
			if op == code.OpCall {
				argc = int(ins[ip])
				ip++
			} else {
				// stack: fn recv args...   x.नाम(args) is नाम(x, args)
				name := vm.consts[int(ins[ip])<<8|int(ins[ip+1])].(*object.String)
				n, parens := int(ins[ip+2]), ins[ip+3] == 1
				ip += 4
				base := vm.sp - n - 2
				h, isHash := vm.stack[base+1].(*object.Hash)
				argc = n + 1
				if isHash {
					v, found := h.Get(name)
					if found && !parens && n == 0 { // मान्छे.नाम reads the key
						vm.sp = base
						vm.push(v)
						continue
					}
					if found && parens && core.IsCallable(v) {
						// गणित.वर्गमूल(८१): call the function in the key, without
						// the शब्दकोश as first argument. stack: v args...
						vm.stack[base] = v
						copy(vm.stack[base+1:], vm.stack[base+2:vm.sp])
						vm.sp--
						argc = n
					}
				}
				if vm.stack[base] == nil {
					return nil, vm.err(core.MethodNotFound(line(pos), name.Value, isHash))
				}
			}
			callee := vm.stack[vm.sp-1-argc]
			switch f := callee.(type) {
			case *object.Closure:
				fr.ip = ip
				if e := vm.callClosure(f, argc, line(pos)); e != nil {
					return nil, vm.err(e)
				}
				fr = &vm.frames[vm.fi-1]
				ins, ip = fr.cl.Fn.Instructions, 0
				vm.useModule(fr.cl.Mod)
			case *object.Builtin:
				fr.ip = ip
				args := make([]object.Object, argc)
				copy(args, vm.stack[vm.sp-argc:vm.sp])
				res := f.Fn(vm, line(pos), args...)
				if e, ok := res.(*object.Error); ok {
					return nil, vm.err(e)
				}
				vm.sp -= argc + 1
				vm.push(res)
			default:
				return nil, vm.err(core.NotCallable(line(pos), callee))
			}

		case code.OpReturnValue:
			ret := vm.stack[vm.sp-1]
			vm.fi--
			if vm.fi == 0 { // the main program ended (or used "फर्काउ")
				return ret, nil
			}
			vm.sp = fr.bp - 1 // drop the locals and the function itself
			if vm.fi == stop {
				return ret, nil
			}
			vm.push(ret)
			fr = &vm.frames[vm.fi-1]
			ins, ip = fr.cl.Fn.Instructions, fr.ip
			if fr.cl.Mod != vm.cur { // back into another module
				if vm.cur.Library && !fr.cl.Mod.Library {
					core.LeaveLibrary() // back from library code into the caller's
				}
				vm.useModule(fr.cl.Mod)
			}

		case code.OpClosure:
			fn := vm.consts[int(ins[ip])<<8|int(ins[ip+1])].(*object.CompiledFunction)
			n := int(ins[ip+2])
			ip += 3
			free := make([]*object.Cell, n)
			for i := 0; i < n; i++ {
				free[i] = vm.stack[vm.sp-n+i].(*object.Cell)
			}
			vm.sp -= n
			vm.push(&object.Closure{Fn: fn, Free: free, Mod: fr.cl.Mod})

		// ── हरेक ──
		case code.OpIterStart:
			items, e := core.Items(line(pos), vm.stack[vm.sp-1])
			if e != nil {
				return nil, vm.err(e)
			}
			vm.stack[vm.sp-1] = &iterator{items: items}
		case code.OpIterNext:
			it := vm.stack[vm.sp-1].(*iterator)
			if it.next >= len(it.items) {
				ip = int(ins[ip])<<8 | int(ins[ip+1])
				continue
			}
			p := it.items[it.next]
			it.next++
			vm.push(p.First)
			if ins[ip+2] == 1 {
				vm.push(p.Second)
			}
			ip += 3

		case code.OpError:
			if ins[ip] == 0 {
				return nil, vm.err(core.BreakOutsideLoop(line(pos)))
			}
			return nil, vm.err(core.NextOutsideLoop(line(pos)))
		}
	}
}

var opNames = map[code.Opcode]string{
	code.OpAdd: "+", code.OpSub: "-", code.OpMul: "*", code.OpDiv: "/", code.OpMod: "%",
	code.OpLess: "<", code.OpGreater: ">", code.OpLessEqual: "<=", code.OpGreaterEqual: ">=",
	code.OpRange: "..",
}

// intOp is the fast path for two integers. It returns nil for anything it
// leaves to core (dividing by zero, ranges), so the error text stays the same.
func intOp(op code.Opcode, a, b int64) object.Object {
	switch op {
	case code.OpAdd:
		return &object.Integer{Value: a + b}
	case code.OpSub:
		return &object.Integer{Value: a - b}
	case code.OpMul:
		return &object.Integer{Value: a * b}
	case code.OpDiv:
		if b != 0 {
			return &object.Integer{Value: a / b}
		}
	case code.OpMod:
		if b != 0 {
			return &object.Integer{Value: a % b}
		}
	case code.OpLess:
		return core.Bool(a < b)
	case code.OpGreater:
		return core.Bool(a > b)
	case code.OpLessEqual:
		return core.Bool(a <= b)
	case code.OpGreaterEqual:
		return core.Bool(a >= b)
	}
	return nil
}
