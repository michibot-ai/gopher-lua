package lua

// A line hook: the smallest thing a step debugger needs. gopher-lua (v1.1.2) has the debug
// library (getinfo/getlocal/getstack) but no debug.sethook, so a breakpoint-on-a-line is
// impossible without this. The line of every instruction is already compiled in
// (LFunction.Proto.DbgSourcePositions, one entry per Pc), so the hook is a handful of lines in
// the VM loop rather than a new mechanism.

// LineHook is called before a Lua instruction whose source line differs from the one before it,
// in the same frame. It is the equivalent of Lua's LUA_MASKLINE hook.
type LineHook func(L *LState, dbg *Debug)

// SetLineHook installs h. A nil h removes it.
func (ls *LState) SetLineHook(h LineHook) {
	ls.lineHook = h
	ls.hookedFrame = nil
	ls.hookedLine = -1
}

// fireLineHook is called from the VM loop with the frame about to execute an instruction.
func fireLineHook(ls *LState, cf *callFrame) {
	if ls.lineHook == nil || cf == nil || cf.Fn == nil || cf.Fn.IsG {
		return
	}
	pos := cf.Fn.Proto.DbgSourcePositions
	i := cf.Pc - 1
	if i < 0 || i >= len(pos) {
		return
	}
	line := pos[i]
	if ls.hookedFrame == cf && ls.hookedLine == line {
		return
	}
	ls.hookedFrame, ls.hookedLine = cf, line
	dbg := &Debug{frame: cf}
	ls.GetInfo("Sl", dbg, LNil)
	ls.lineHook(ls, dbg)
}

// CurrentLine is the line the current frame is on, -1 when there is none. It is the one
// accessor the hook needs and is deliberately the same answer debug.getinfo("l") gives.
func (ls *LState) CurrentLine() int {
	dbg := &Debug{frame: ls.currentFrame}
	ls.GetInfo("l", dbg, LNil)
	return dbg.CurrentLine
}
