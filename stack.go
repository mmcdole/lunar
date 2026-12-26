package lua

import "unsafe"

// stackCapacity grows either stack by half without exceeding its configured
// limit. The caller has already checked required against that limit.
func stackCapacity(current, initial, required, limit int) int {
	capacity := min(max(current, initial), limit)
	for capacity < required {
		growth := max(1, capacity/2)
		if growth > limit-capacity {
			return limit
		}
		capacity += growth
	}
	return capacity
}

func (thread *threadObject) reserveValues(required int) {
	limit := thread.valueLimit()
	if required < 0 || required > limit {
		panic("lua: invalid value stack reservation")
	}
	if required <= len(thread.values) {
		return
	}
	if required <= cap(thread.values) {
		thread.values = thread.values[:required]
		return
	}

	previousCapacity := cap(thread.values)
	capacity := stackCapacity(previousCapacity, 16, required, limit)
	grown := make([]slot, required, capacity)
	copy(grown, thread.values)
	thread.values = grown
	thread.owner.collection.chargeCapacityGrowth(
		previousCapacity,
		cap(thread.values),
		uint64(unsafe.Sizeof(slot{})),
	)
	for upvalue := thread.openUpvalues; upvalue != nil; upvalue = upvalue.next {
		upvalue.cell = &thread.values[upvalue.stackIndex()]
	}
}

func (thread *threadObject) reserveFrames(required int) {
	limit := thread.frameLimit()
	if required < 0 || required > limit {
		panic("lua: invalid call frame reservation")
	}
	if required <= cap(thread.frames) {
		return
	}

	previousCapacity := cap(thread.frames)
	capacity := stackCapacity(previousCapacity, 8, required, limit)
	grown := make([]activation, len(thread.frames), capacity)
	copy(grown, thread.frames)
	thread.frames = grown
	thread.owner.collection.chargeCapacityGrowth(
		previousCapacity,
		cap(thread.frames),
		uint64(unsafe.Sizeof(activation{})),
	)
}

// fillNil stores nil into a register range. Frames are short and their slots
// usually hold scalars already, so plain stores beat testing each old value;
// a write barrier runs only while the Go collector is marking.
func (thread *threadObject) fillNil(from, to int) {
	for index := from; index < to; index++ {
		thread.values[index] = slot{bits: nilSlotBits}
	}
}

func (thread *threadObject) clearInactive(from, to int) {
	if from < 0 {
		from = 0
	}
	if to > len(thread.values) {
		to = len(thread.values)
	}
	for index := from; index < to; index++ {
		thread.values[index] = slot{}
	}
}

func (thread *threadObject) liveValueExtent() int {
	if thread.frameExtent > thread.top {
		return thread.frameExtent
	}
	return thread.top
}

func (thread *threadObject) clearDeadSuffix(previousExtent int) {
	liveExtent := thread.liveValueExtent()
	if liveExtent < previousExtent {
		thread.clearInactive(liveExtent, previousExtent)
	}
}
