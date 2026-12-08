package prompt

import "testing"

type nopWriter struct {
	VT100Writer
}

func (nopWriter) Flush() error { return nil }

func newFlagTestPrompt() *Prompt {
	w := &nopWriter{}
	registerConsoleWriter(w)
	return &Prompt{
		buf: NewBuffer(),
		renderer: &Render{
			prefix:             "> ",
			out:                w,
			row:                24,
			col:                80,
			livePrefixCallback: func() (string, bool) { return "", false },
		},
		history:     NewHistory(),
		completion:  NewCompletionManager(func(Document) []Suggest { return nil }, 6),
		keyBindMode: EmacsKeyBind,
	}
}

func TestControlCSetsStateFlags(t *testing.T) {
	IsControlC = false
	IsNeedPrint = false
	t.Cleanup(func() {
		IsControlC = false
		IsNeedPrint = false
	})

	p := newFlagTestPrompt()
	shouldExit, exec := p.feed([]byte{0x03})
	if shouldExit || exec != nil {
		t.Fatalf("Ctrl+C should abandon the line, shouldExit=%v exec=%v", shouldExit, exec)
	}
	if !IsControlC {
		t.Fatal("IsControlC was not set")
	}
	if !IsNeedPrint {
		t.Fatal("IsNeedPrint was not set")
	}
	if p.buf.Text() != "" {
		t.Fatalf("buffer = %q, want empty", p.buf.Text())
	}
}

func TestControlLSetsNeedPrint(t *testing.T) {
	IsControlC = false
	IsNeedPrint = false
	t.Cleanup(func() {
		IsControlC = false
		IsNeedPrint = false
	})

	p := newFlagTestPrompt()
	p.buf.InsertText("keep", false, true)
	shouldExit, exec := p.feed([]byte{0x0c})
	if shouldExit || exec != nil {
		t.Fatalf("Ctrl+L should only clear the screen, shouldExit=%v exec=%v", shouldExit, exec)
	}
	if IsControlC {
		t.Fatal("Ctrl+L set IsControlC")
	}
	if !IsNeedPrint {
		t.Fatal("IsNeedPrint was not set")
	}
	if p.buf.Text() != "keep" {
		t.Fatalf("buffer = %q, want keep", p.buf.Text())
	}
}
