package nanolex

import "errors"

var EOF = errors.New("EOF")

type impl struct {
	input    []rune
	position int
	peeking  int
	current  rune
}

func New(input string) *impl {
	inst := &impl{}
	inst.input = []rune(input)
	inst.position = 0
	inst.peeking = 0
	inst.current = 0
	inst.Read()

	return inst
}

func (inst *impl) Read() (rune, error) {
	output := inst.current
	if inst.peeking >= len(inst.input) {
		inst.current = 0
		return output, EOF
	}
	inst.current = inst.input[inst.peeking]
	inst.position = inst.peeking
	inst.peeking += 1
	return output, nil
}

func (inst *impl) ReadN(n int) string {
	output := ""
	for range n {
		res, e := inst.Read()
		if e == EOF {
			break
		}
		output += string(res)
	}
	return output
}

func (inst *impl) Peek(offsets ...int) (rune, error) {
	n := 0
	for _, v := range offsets {
		n += v
	}
	if inst.peeking+n >= len(inst.input) {
		return 0, EOF
	}
	return inst.input[inst.peeking+n], nil
}

func (inst *impl) ReadUntil(c rune) string {
	if inst.current == c {
		return ""
	}
	output := ""
	for inst.current != c && inst.current != 0 {
		output += string(inst.current)
		inst.Read()
	}
	return output
}
func (inst *impl) ReadUntilNot(c rune) string {
	if inst.current != c {
		return ""
	}
	output := ""
	for inst.current == c && inst.current != 0 {
		output += string(inst.current)
		inst.Read()
	}
	return output
}
func (inst *impl) ReadUntilEOF() string {
	if inst.current == 0 {
		return ""
	}
	output := ""
	for inst.current != 0 {
		output += string(inst.current)
		inst.Read()
	}
	return output
}

func (inst *impl) PeekUntil(c rune, offsets ...int) (string, error) {
	offset := 0
	for _, v := range offsets {
		offset += v
	}
	o, e := inst.Peek(offset)
	if e != nil {
		return "", e
	}
	output := string(o)
	if o == c {
		return output, nil
	}
	for true {
		q, e_f := inst.Peek(len(output))
		if e_f != nil {
			return output, e_f
		}
		output += string(q)
		if q == c {
			break
		}
	}
	return output, nil
}

func (inst *impl) ReadUntilPair(l, r rune) (string, error) {
	output := inst.ReadUntil(l)
	balance := 1
	for balance != 0 {
		inst.Read()
		if inst.current == 0 {
			return output, nil
		}
		if inst.current == l {
			balance++
		}
		if inst.current == r {
			balance--
		}
		output += string(inst.current)
	}
	return output, nil
}

func (inst *impl) PeekUntilPair(l, r rune, offsets ...int) (string, error) {
	offset := 0
	for _, v := range offsets {
		offset += v
	}
	output, o_e := inst.PeekUntil(l, offsets...)
	if o_e != nil {
		return output, o_e
	}
	balance := 1
	local_offset := len(output)
	for balance != 0 {
		c, e := inst.Peek(offset + local_offset)
		if e != nil {
			return output, e
		}
		if c == l {
			balance++
		}
		if c == r {
			balance--
		}
		output += string(c)
		local_offset++
	}
	return output, nil
}
