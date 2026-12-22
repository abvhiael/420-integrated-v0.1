package matcher

// Restricted deterministic constructor replay for immutable runtime values.
// This is NOT a general EVM. Unknown opcodes, external context/state, calls,
// writes to storage, invalid jumps, oversized memory and exhausted budgets
// fail closed. Exact creation bytes and every non-immutable runtime byte must
// already agree. No runtime values are copied from the deployment under review.
import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/420integrated/420-integrated/verify/compiler"
	"github.com/420integrated/420-integrated/verify/evidence"
	"github.com/420integrated/420-integrated/verify/submission"
)

const replayMaxMemory = 1 << 20
const replayMaxSteps = 20000

func replayImmutableRuntime(chain evidence.DeploymentEvidence, b compiler.BuildEvidence, s submission.Submission, canonical, template string) (bool, string) {
	if chain.Creation == nil || chain.Creation.TransactionValue != "0x0" || compiler.ValidateBuildEvidence(b, s) != nil {
		return false, "creation context missing/nonzero or build evidence invalid"
	}
	creation, e := normalizeBytecode(b.CreationBytecode)
	if e != nil {
		return false, "compiled creation malformed"
	}
	args, e := normalizeBytecode(s.Build.ConstructorArguments)
	if e != nil {
		return false, "constructor arguments malformed"
	}
	actual, e := normalizeBytecode(chain.Creation.CreationBytecode)
	if e != nil || actual != creation+args[2:] {
		return false, "creation transaction bytes differ"
	}
	raw, e := hex.DecodeString(actual[2:])
	if e != nil || len(raw) > replayMaxMemory {
		return false, "creation exceeds replay bound"
	}
	expected, e := hex.DecodeString(canonical[2:])
	if e != nil {
		return false, "observed runtime malformed"
	}
	base, e := hex.DecodeString(template[2:])
	if e != nil || len(base) != len(expected) || len(base) == 0 || len(base) > 24576 {
		return false, "runtime length differs or exceeds bound"
	}
	type ref struct {
		Start  int `json:"start"`
		Length int `json:"length"`
	}
	var doc struct {
		Contracts map[string]map[string]struct {
			EVM struct {
				Deployed struct {
					Refs map[string][]ref `json:"immutableReferences"`
				} `json:"deployedBytecode"`
			} `json:"evm"`
		} `json:"contracts"`
	}
	if json.Unmarshal(b.CompilerOutput, &doc) != nil {
		return false, "compiler output malformed"
	}
	refs := doc.Contracts[s.TargetSource][s.TargetContract].EVM.Deployed.Refs
	if len(refs) == 0 {
		return false, "immutable reference map missing"
	}
	mask := make([]bool, len(base))
	for _, rs := range refs {
		if len(rs) == 0 {
			return false, "empty immutable ranges"
		}
		for _, r := range rs {
			if r.Start < 0 || r.Length <= 0 || r.Start > len(base) || r.Length > len(base)-r.Start {
				return false, "invalid immutable range"
			}
			for i := r.Start; i < r.Start+r.Length; i++ {
				if mask[i] || base[i] != 0 {
					return false, "overlapping/nonzero immutable template"
				}
				mask[i] = true
			}
		}
	}
	for i := range base {
		if !mask[i] && base[i] != expected[i] {
			return false, "non-immutable runtime bytes differ"
		}
	}
	got, ok, reason := pureCreationDiagnostic(raw, (len(creation)-2)/2)
	if !ok {
		return false, reason
	}
	if !bytes.Equal(got, expected) {
		return false, "replayed runtime differs"
	}
	return true, ""
}
func pureCreation(code []byte, programLen int) ([]byte, bool) {
	out, ok, _ := pureCreationDiagnostic(code, programLen)
	return out, ok
}
func pureCreationDiagnostic(code []byte, programLen int) ([]byte, bool, string) {
	if programLen <= 0 || programLen > len(code) || len(code) > replayMaxMemory {
		return nil, false, "invalid or exhausted bounded constructor execution"
	}
	// Validate jump destinations only within the compiled initcode, never within
	// PUSH immediate data or separately appended constructor arguments.
	jumps := make(map[int]bool)
	for i := 0; i < programLen; {
		op := code[i]
		if op == 0x5b {
			jumps[i] = true
		}
		i++
		if op >= 0x60 && op <= 0x7f {
			i += int(op - 0x5f)
		}
	}
	stack := make([]*big.Int, 0, 32)
	mem := []byte{}
	pc := 0
	work := 0
	mod := new(big.Int).Lsh(big.NewInt(1), 256)
	push := func(v *big.Int) bool {
		if len(stack) >= 1024 {
			return false
		}
		stack = append(stack, new(big.Int).Mod(v, mod))
		return true
	}
	pop := func() (*big.Int, bool) {
		if len(stack) == 0 {
			return nil, false, "invalid or exhausted bounded constructor execution"
		}
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v, true
	}
	index := func(v *big.Int) (int, bool) {
		if v == nil || v.Sign() < 0 || !v.IsUint64() || v.Uint64() > replayMaxMemory {
			return 0, false
		}
		return int(v.Uint64()), true
	}
	reserve := func(off, n int) bool {
		if off < 0 || n < 0 || off > replayMaxMemory || n > replayMaxMemory-off {
			return false
		}
		if n == 0 {
			return true
		}
		end := (off + n + 31) &^ 31
		if end > replayMaxMemory {
			return false
		}
		if end > len(mem) {
			mem = append(mem, make([]byte, end-len(mem))...)
		}
		return true
	}
	for step := 0; step < replayMaxSteps; step++ {
		if pc >= programLen {
			return nil, false, "invalid or exhausted bounded constructor execution"
		}
		op := code[pc]
		pc++
		switch {
		case op == 0x5f:
			if !push(big.NewInt(0)) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op >= 0x60 && op <= 0x7f:
			n := int(op - 0x5f)
			if pc+n > programLen || !push(new(big.Int).SetBytes(code[pc:pc+n])) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			pc += n
		case op >= 0x80 && op <= 0x8f:
			n := int(op - 0x7f)
			if len(stack) < n || !push(stack[len(stack)-n]) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op >= 0x90 && op <= 0x9f:
			n := int(op - 0x8f)
			if len(stack) <= n {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			i, j := len(stack)-1, len(stack)-1-n
			stack[i], stack[j] = stack[j], stack[i]
		case op == 0x50:
			if _, ok := pop(); !ok {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op == 0x34: // nonpayable pure replay with zero call value; other external context rejected.
			if !push(big.NewInt(0)) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op == 0x38:
			if !push(big.NewInt(int64(len(code)))) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op == 0x58:
			if !push(big.NewInt(int64(pc - 1))) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op == 0x59:
			if !push(big.NewInt(int64(len(mem)))) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op == 0x5b:
		case op == 0x56 || op == 0x57:
			a, ok := pop()
			if !ok {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			if op == 0x57 {
				cond, ok := pop()
				if !ok {
					return nil, false, "invalid or exhausted bounded constructor execution"
				}
				if cond.Sign() == 0 {
					continue
				}
			}
			dest, ok := index(a)
			if !ok || !jumps[dest] {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			pc = dest
		case op == 0x39:
			a, x := pop()
			b, y := pop()
			c, z := pop()
			if !x || !y || !z {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			off, x := index(a)
			src, y := index(b)
			n, z := index(c)
			if !x || !y || !z || !reserve(off, n) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			work += n
			if work > 8*replayMaxMemory {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			for i := 0; i < n; i++ {
				mem[off+i] = 0
				if src+i < len(code) {
					mem[off+i] = code[src+i]
				}
			}
		case op == 0x51 || op == 0x52 || op == 0x53:
			a, ok := pop()
			if !ok {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			off, ok := index(a)
			if !ok {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			n := 32
			if op == 0x53 {
				n = 1
			}
			if !reserve(off, n) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			if op == 0x51 {
				if !push(new(big.Int).SetBytes(mem[off : off+32])) {
					return nil, false, "invalid or exhausted bounded constructor execution"
				}
			} else {
				b, ok := pop()
				if !ok {
					return nil, false, "invalid or exhausted bounded constructor execution"
				}
				if op == 0x53 {
					mem[off] = byte(b.Uint64())
				} else {
					b.FillBytes(mem[off : off+32])
				}
			}
		case op == 0xf3:
			a, x := pop()
			b, y := pop()
			if !x || !y {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			off, x := index(a)
			n, y := index(b)
			if !x || !y || n == 0 || n > 24576 || !reserve(off, n) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			return append([]byte(nil), mem[off:off+n]...), true, ""
		case op == 0x15 || op == 0x19:
			a, ok := pop()
			if !ok {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			v := new(big.Int)
			if op == 0x15 {
				if a.Sign() == 0 {
					v.SetInt64(1)
				}
			} else {
				v.Xor(a, new(big.Int).Sub(mod, big.NewInt(1)))
			}
			if !push(v) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		case op == 0x01 || op == 0x02 || op == 0x03 || op == 0x04 || op == 0x06 || op == 0x10 || op == 0x11 || op == 0x12 || op == 0x13 || op == 0x14 || op == 0x16 || op == 0x17 || op == 0x18 || op == 0x1a || op == 0x1b || op == 0x1c:
			a, x := pop()
			b, y := pop()
			if !x || !y {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
			v := new(big.Int)
			switch op {
			case 0x01:
				v.Add(a, b)
			case 0x02:
				v.Mul(a, b)
			case 0x03:
				v.Sub(a, b)
			case 0x04:
				if b.Sign() != 0 {
					v.Div(a, b)
				}
			case 0x06:
				if b.Sign() != 0 {
					v.Mod(a, b)
				}
			case 0x10:
				if a.Cmp(b) < 0 {
					v.SetInt64(1)
				}
			case 0x11:
				if a.Cmp(b) > 0 {
					v.SetInt64(1)
				}
			case 0x12, 0x13:
				// EVM signed comparison uses two's-complement 256-bit operands.
				cmp := a.Cmp(b)
				if a.Bit(255) != b.Bit(255) {
					if a.Bit(255) == 1 {
						cmp = -1
					} else {
						cmp = 1
					}
				}
				if (op == 0x12 && cmp < 0) || (op == 0x13 && cmp > 0) {
					v.SetInt64(1)
				}
			case 0x14:
				if a.Cmp(b) == 0 {
					v.SetInt64(1)
				}
			case 0x16:
				v.And(a, b)
			case 0x17:
				v.Or(a, b)
			case 0x18:
				v.Xor(a, b)
			case 0x1a:
				if a.IsUint64() && a.Uint64() < 32 {
					v.Rsh(b, uint(8*(31-a.Uint64())))
					v.And(v, big.NewInt(255))
				}
			case 0x1b:
				if a.IsUint64() && a.Uint64() < 256 {
					v.Lsh(b, uint(a.Uint64()))
				}
			case 0x1c:
				if a.IsUint64() && a.Uint64() < 256 {
					v.Rsh(b, uint(a.Uint64()))
				}
			}
			if !push(v) {
				return nil, false, "invalid or exhausted bounded constructor execution"
			}
		default:
			return nil, false, fmt.Sprintf("unsupported constructor opcode 0x%02x at offset %d", op, pc-1)
		}
	}
	return nil, false, "invalid or exhausted bounded constructor execution"
}
