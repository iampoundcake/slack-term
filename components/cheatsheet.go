package components

import "github.com/erroneousboat/termui"

// cheatsheetItems is the static list of keyboard shortcuts shown in the
// persistent Shortcuts panel. Kept concise so it fits a narrow column.
var cheatsheetItems = []string{
	" j / k     chan down/up",
	" Ctrl-f/b  page down/up",
	" } / {     next/prev section",
	" z / Z     collapse/expand",
	" g / G     top / bottom",
	" /         search",
	" /#@%…     scoped search",
	" n / N     next/prev match",
	" '         jump to unread",
	" i         insert (type)",
	" Enter     send message",
	" Esc       command mode",
	" PgDn/PgUp scroll messages",
	" K / J     thread down/up",
	" q         quit",
	" F1        help",
}

// Cheatsheet is a static, always-visible panel listing keyboard shortcuts.
type Cheatsheet struct {
	List *termui.List
}

// CreateCheatsheetComponent constructs the Shortcuts panel.
func CreateCheatsheetComponent() *Cheatsheet {
	c := &Cheatsheet{List: termui.NewList()}
	c.List.BorderLabel = "Shortcuts"
	c.List.Items = cheatsheetItems
	c.List.Height = c.ContentHeight()
	return c
}

// ContentHeight is the height needed to show every shortcut line plus borders.
func (c *Cheatsheet) ContentHeight() int {
	return len(cheatsheetItems) + 2
}

// SetHeight sets the panel height (used when stacking threads beneath it).
func (c *Cheatsheet) SetHeight(h int) {
	c.List.Height = h
}

// Buffer implements interface termui.Bufferer
func (c *Cheatsheet) Buffer() termui.Buffer {
	return c.List.Buffer()
}

// GetHeight implements interface termui.GridBufferer
func (c *Cheatsheet) GetHeight() int {
	return c.List.Block.GetHeight()
}

// SetWidth implements interface termui.GridBufferer
func (c *Cheatsheet) SetWidth(w int) {
	c.List.SetWidth(w)
}

// SetX implements interface termui.GridBufferer
func (c *Cheatsheet) SetX(x int) {
	c.List.SetX(x)
}

// SetY implements interface termui.GridBufferer
func (c *Cheatsheet) SetY(y int) {
	c.List.SetY(y)
}
