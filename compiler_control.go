package lua

// jumpList links unresolved jumps through their sBx operands, using -1
// to end the chain. Store both endpoints so joining lists is constant time
// even for long and/or expressions. The head is one-based to keep zero empty.
type jumpList struct {
	head int
	tail int
}

var emptyJumpList jumpList

func jumpAt(pc int) jumpList {
	return jumpList{head: pc + 1, tail: pc}
}

func (list jumpList) pc() int {
	if list == emptyJumpList {
		panic("lua: empty jump list has no program counter")
	}
	return list.head - 1
}

func (function *functionState) emitJump(line uint32) jumpList {
	pc := function.emitAsBx(opJump, 0, -1, line)
	function.unresolvedJumps++
	return jumpAt(pc)
}

func (function *functionState) joinJumps(
	first jumpList,
	second jumpList,
) (jumpList, *Error) {
	if first == emptyJumpList {
		return second, nil
	}
	if second == emptyJumpList {
		return first, nil
	}

	if syntaxError := function.setControlTarget(first.tail, second.pc()); syntaxError != nil {
		return emptyJumpList, syntaxError
	}
	first.tail = second.tail
	return first, nil
}

func (function *functionState) patchJumps(
	list jumpList,
	target int,
) *Error {
	if target < 0 || target > len(function.builder.code) {
		panic("lua: invalid jump patch target")
	}
	for list != emptyJumpList {
		next := function.nextJump(list)
		if syntaxError := function.setJump(list, target); syntaxError != nil {
			return syntaxError
		}
		function.unresolvedJumps--
		list = next
	}
	return nil
}

func (function *functionState) patchJumpsToHere(list jumpList) *Error {
	return function.patchJumps(list, function.currentPC())
}

func (function *functionState) invertComparison(jump jumpList) {
	pc := jump.pc()
	if pc == 0 {
		panic("lua: comparison jump has no controlling instruction")
	}
	control := function.builder.code[pc-1]
	switch control.opcode() {
	case opEqual, opLessThan, opLessEqual:
	default:
		panic("lua: jump is not controlled by a comparison")
	}
	function.builder.code[pc-1] = control.withA(1 - control.a())
}

func (function *functionState) patchTestDestination(
	jump jumpList,
	register int,
) bool {
	pc := jump.pc()
	if pc == 0 {
		return false
	}
	controlPC := pc - 1
	control := function.builder.code[controlPC]
	if control.opcode() != opTestSet {
		return false
	}
	if register != noRegister && register != control.b() {
		function.builder.code[controlPC] = control.withA(register)
	} else {
		function.builder.code[controlPC] = makeABC(
			opTest,
			control.b(),
			0,
			control.c(),
		)
	}
	return true
}

func (function *functionState) jumpListNeedsValue(list jumpList) bool {
	for list != emptyJumpList {
		pc := list.pc()
		if pc == 0 ||
			function.builder.code[pc-1].opcode() != opTestSet {
			return true
		}
		list = function.nextJump(list)
	}
	return false
}

func (function *functionState) patchConditionalJumps(
	list jumpList,
	valueTarget int,
	register int,
	defaultTarget int,
) *Error {
	for list != emptyJumpList {
		next := function.nextJump(list)
		target := defaultTarget
		if function.patchTestDestination(list, register) {
			target = valueTarget
		}
		if syntaxError := function.setJump(list, target); syntaxError != nil {
			return syntaxError
		}
		function.unresolvedJumps--
		list = next
	}
	return nil
}

func (function *functionState) patchConditionToHere(
	list jumpList,
) *Error {
	return function.patchCondition(list, function.currentPC())
}

func (function *functionState) patchCondition(
	list jumpList,
	target int,
) *Error {
	return function.patchConditionalJumps(
		list,
		target,
		noRegister,
		target,
	)
}

func (function *functionState) discardJumpValues(list jumpList) {
	for list != emptyJumpList {
		function.patchTestDestination(list, noRegister)
		list = function.nextJump(list)
	}
}

func (function *functionState) nextJump(list jumpList) jumpList {
	pc := list.pc()
	if pc < 0 ||
		pc >= len(function.builder.code) ||
		function.builder.code[pc].opcode() != opJump {
		panic("lua: malformed pending jump list")
	}
	offset := function.builder.code[pc].sbx()
	if offset == -1 {
		return emptyJumpList
	}
	next := pc + 1 + offset
	if next < 0 ||
		next >= len(function.builder.code) ||
		function.builder.code[next].opcode() != opJump {
		panic("lua: malformed pending jump link")
	}
	return jumpList{head: next + 1, tail: list.tail}
}

func (function *functionState) setJump(
	list jumpList,
	target int,
) *Error {
	return function.setControlTarget(list.pc(), target)
}

func (function *functionState) setControlTarget(
	pc int,
	target int,
) *Error {
	if pc < 0 || pc >= len(function.builder.code) {
		panic("lua: invalid control instruction")
	}
	offset := target - (pc + 1)
	if offset < -maxOperandsBx || offset > maxOperandsBx {
		line := uint32(function.builder.debug.lines[pc])
		return newSourceSyntaxError(
			function.unit.sourceName.text,
			line,
			"control structure is too long",
		)
	}
	function.builder.code[pc] = function.builder.code[pc].withSBx(offset)
	return nil
}

// conditionFalseExits lowers a condition with its truthy path falling
// through and returns every pending false exit.
func (parser *sourceParser) conditionFalseExits(
	value *compiledExpression,
	line uint32,
) (jumpList, *Error) {
	emitter := parser.function
	if value.kind == expressionConstant {
		if !constantTruth(value.constant) {
			exit := emitter.emitJump(line)
			var syntaxError *Error
			value.falseExits, syntaxError = emitter.joinJumps(
				exit,
				value.falseExits,
			)
			if syntaxError != nil {
				return emptyJumpList, syntaxError
			}
		}
		if syntaxError := emitter.patchConditionToHere(
			value.trueExits,
		); syntaxError != nil {
			return emptyJumpList, syntaxError
		}
		value.trueExits = emptyJumpList
	} else if syntaxError := parser.fallThroughOn(
		value,
		true,
		line,
	); syntaxError != nil {
		return emptyJumpList, syntaxError
	}

	exits := value.falseExits
	value.falseExits = emptyJumpList
	if emitter.registerTop != emitter.registerFloor {
		panic("lua: condition retained temporary registers")
	}
	return exits, nil
}

// fallThroughOn lets the requested truth value continue at the next
// instruction and keeps the opposite exits pending for short-circuiting.
func (parser *sourceParser) fallThroughOn(
	value *compiledExpression,
	truth bool,
	line uint32,
) *Error {
	var exit jumpList
	if value.kind == expressionCondition {
		exit = jumpAt(value.info)
		if truth {
			parser.function.invertComparison(exit)
		}
		value.kind = expressionInvalid
	} else if value.kind != expressionConstant || constantTruth(value.constant) != truth {
		var syntaxError *Error
		exit, syntaxError = parser.emitValueExit(value, !truth, line)
		if syntaxError != nil {
			return syntaxError
		}
	}
	continuing, pending := &value.trueExits, &value.falseExits
	if !truth {
		continuing, pending = pending, continuing
	}
	var syntaxError *Error
	*pending, syntaxError = parser.function.joinJumps(*pending, exit)
	if syntaxError != nil {
		return syntaxError
	}
	if syntaxError = parser.function.patchConditionToHere(*continuing); syntaxError != nil {
		return syntaxError
	}
	*continuing = emptyJumpList
	return nil
}

func (parser *sourceParser) emitValueExit(
	value *compiledExpression,
	truth bool,
	line uint32,
) (jumpList, *Error) {
	if register, ok := parser.function.takeDeferredNot(value); ok {
		condition := 1
		if truth {
			condition = 0
		}
		parser.function.emitABC(
			opTest,
			register,
			0,
			condition,
			line,
		)
		return parser.function.emitJump(line), nil
	}

	register, syntaxError := parser.expressionValueToRegister(value, line)
	if syntaxError != nil {
		return emptyJumpList, syntaxError
	}
	condition := 0
	if truth {
		condition = 1
	}
	parser.function.emitABC(
		opTestSet,
		noRegister,
		register,
		condition,
		line,
	)
	exit := parser.function.emitJump(line)
	parser.releaseExpressionTemporaries(*value)
	return exit, nil
}

func constantTruth(value slot) bool {
	switch value.kind() {
	case NilKind:
		return false
	case BoolKind:
		return value.isTrue()
	default:
		return true
	}
}
