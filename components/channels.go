package components

import (
	"fmt"
	"html"
	"strings"

	"github.com/erroneousboat/termui"
	"github.com/lithammer/fuzzysearch/fuzzy"
)

const (
	IconOnline       = "●"
	IconOffline      = "○"
	IconChannel      = "#"
	IconGroup        = "☰"
	IconIM           = "●"
	IconMpIM         = "☰"
	IconNotification = "*"

	PresenceAway   = "away"
	PresenceActive = "active"

	ChannelTypeChannel = "channel"
	ChannelTypeGroup   = "group"
	ChannelTypeIM      = "im"
	ChannelTypeMpIM    = "mpim"

	// ChannelTypeHeader marks a non-selectable section divider row in the
	// channel list (e.g. "Channels", "DMs"). The cursor skips these.
	ChannelTypeHeader = "header"

	// maxRecent caps how many recently-opened conversations are shown.
	maxRecent = 8

	// Section titles for the grouped channel list.
	SectionRecently = "Recently"
	SectionChannels = "Channels"
	SectionDMs      = "DMs"
	SectionMpDMs    = "Multi-person DMs"
)

type ChannelItem struct {
	ID           string
	Name         string
	Topic        string
	Type         string
	UserID       string
	Presence     string
	Notification bool

	// Header-row fields (Type == ChannelTypeHeader): whether the section is
	// collapsed and how many items it holds.
	Collapsed bool
	Count     int

	StylePrefix string
	StyleIcon   string
	StyleText   string
}

// ToString will set the label of the channel, how it will be
// displayed on screen. Based on the type, different icons are
// shown, as well as an optional notification icon.
func (c ChannelItem) IsHeader() bool {
	return c.Type == ChannelTypeHeader
}

func (c ChannelItem) ToString() string {
	// Section headers render as a distinct, bold divider row. Collapsed
	// sections show an item count so hidden rows stay discoverable.
	if c.IsHeader() {
		if c.Collapsed {
			return fmt.Sprintf("[▸ %s (%d)](fg-cyan,bold)", strings.ToUpper(c.Name), c.Count)
		}
		return fmt.Sprintf("[▾ %s](fg-cyan,bold)", strings.ToUpper(c.Name))
	}

	var prefix string
	if c.Notification {
		prefix = IconNotification
	} else {
		prefix = " "
	}

	var icon string
	switch c.Type {
	case ChannelTypeChannel:
		icon = IconChannel
	case ChannelTypeGroup:
		icon = IconGroup
	case ChannelTypeMpIM:
		icon = IconMpIM
	case ChannelTypeIM:
		switch c.Presence {
		case PresenceActive:
			icon = IconOnline
		case PresenceAway:
			icon = IconOffline
		default:
			icon = IconIM
		}
	}

	label := fmt.Sprintf(
		"[%s](%s) [%s](%s) [%s](%s)",
		prefix, c.StylePrefix,
		icon, c.StyleIcon,
		c.Name, c.StyleText,
	)

	return label
}

// GetChannelName will return a formatted representation of the
// name of the channel
func (c ChannelItem) GetChannelName() string {
	var channelName string
	if c.Topic != "" {
		channelName = fmt.Sprintf("%s - %s",
			html.UnescapeString(c.Name),
			html.UnescapeString(c.Topic),
		)
	} else {
		channelName = c.Name
	}
	return channelName
}

// Channels is the definition of a Channels component
type Channels struct {
	ChannelItems    []ChannelItem   // rendered rows, including section headers
	baseChannels    []ChannelItem   // canonical channels (no headers), grouped
	recentIDs       []string        // IDs of recently opened channels, newest first
	sectioned       bool            // group into sections (channels rail only, not threads)
	collapsed       map[string]bool // section title -> hidden
	List            *termui.List
	SelectedChannel int // index of which channel is selected from the List
	Offset          int // from what offset are channels rendered
	CursorPosition  int // the y position of the 'cursor'

	SearchMatches  []int // index of the search matches
	SearchPosition int   // current position of a search match
}

// CreateChannels is the constructor for the Channels component. Only this
// constructor enables sectioning; the Threads panel builds a bare &Channels{}
// and stays a flat list. Multi-person DMs start collapsed: they're the
// noisiest and least-used conversation type.
func CreateChannelsComponent(height int) *Channels {
	channels := &Channels{
		List:      termui.NewList(),
		sectioned: true,
		collapsed: map[string]bool{SectionMpDMs: true},
	}

	channels.List.BorderLabel = "Messages"
	channels.List.Height = height

	channels.SelectedChannel = 0
	channels.Offset = 0
	channels.CursorPosition = channels.List.InnerBounds().Min.Y

	return channels
}

// Buffer implements interface termui.Bufferer
func (c *Channels) Buffer() termui.Buffer {
	buf := c.List.Buffer()

	for i, item := range c.ChannelItems[c.Offset:] {

		y := c.List.InnerBounds().Min.Y + i

		if y > c.List.InnerBounds().Max.Y-1 {
			break
		}

		// Set the visible cursor
		var cells []termui.Cell
		if y == c.CursorPosition {
			cells = termui.DefaultTxBuilder.Build(
				item.ToString(), c.List.ItemBgColor, c.List.ItemFgColor)
		} else {
			cells = termui.DefaultTxBuilder.Build(
				item.ToString(), c.List.ItemFgColor, c.List.ItemBgColor)
		}

		// Append ellipsis when overflows
		cells = termui.DTrimTxCls(cells, c.List.InnerWidth())

		x := c.List.InnerBounds().Min.X
		for _, cell := range cells {
			buf.Set(x, y, cell)
			x += cell.Width()
		}

		// When not at the end of the pane fill it up empty characters
		for x < c.List.InnerBounds().Max.X {
			if y == c.CursorPosition {
				buf.Set(x, y,
					termui.Cell{
						Ch: ' ',
						Fg: c.List.ItemBgColor,
						Bg: c.List.ItemFgColor,
					},
				)
			} else {
				buf.Set(
					x, y,
					termui.Cell{
						Ch: ' ',
						Fg: c.List.ItemFgColor,
						Bg: c.List.ItemBgColor,
					},
				)
			}
			x++
		}
	}

	return buf
}

// GetHeight implements interface termui.GridBufferer
func (c *Channels) GetHeight() int {
	return c.List.Block.GetHeight()
}

// SetWidth implements interface termui.GridBufferer
func (c *Channels) SetWidth(w int) {
	c.List.SetWidth(w)
}

// SetX implements interface termui.GridBufferer
func (c *Channels) SetX(x int) {
	c.List.SetX(x)
}

// SetY implements interface termui.GridBufferer
func (c *Channels) SetY(y int) {
	c.List.SetY(y)
}

// SetChannels stores the channels, groups them into sections, builds the
// rendered list and puts the cursor on the first real (non-header) row.
func (c *Channels) SetChannels(channels []ChannelItem) {
	c.baseChannels = channels
	c.rebuild()
	c.SelectedChannel = c.firstSelectable()
	c.CursorPosition = c.List.InnerBounds().Min.Y
	c.Offset = 0
}

// newHeader builds a non-selectable section divider row. The section title
// doubles as the row ID (Slack IDs can't collide with these).
func newHeader(name string) ChannelItem {
	return ChannelItem{Type: ChannelTypeHeader, ID: name, Name: name}
}

// rebuild reconstructs ChannelItems from baseChannels: a "Recently" section
// (channels opened this session, newest first) followed by Channels, DMs and
// Multi-person DMs. Empty sections (and their headers) are omitted; collapsed
// sections show only their header with an item count. Unsectioned components
// (the Threads panel) render baseChannels as-is.
func (c *Channels) rebuild() {
	if !c.sectioned {
		c.ChannelItems = c.baseChannels
		return
	}

	byID := make(map[string]ChannelItem, len(c.baseChannels))
	for _, ch := range c.baseChannels {
		byID[ch.ID] = ch
	}

	var channels, dms, mpdms []ChannelItem
	for _, ch := range c.baseChannels {
		switch ch.Type {
		case ChannelTypeIM:
			dms = append(dms, ch)
		case ChannelTypeMpIM:
			mpdms = append(mpdms, ch)
		default: // public + private channels
			channels = append(channels, ch)
		}
	}

	var recent []ChannelItem
	for _, id := range c.recentIDs {
		if ch, ok := byID[id]; ok {
			recent = append(recent, ch)
		}
	}

	items := make([]ChannelItem, 0, len(c.baseChannels)+4)
	addSection := func(title string, list []ChannelItem) {
		if len(list) == 0 {
			return
		}
		header := newHeader(title)
		header.Collapsed = c.collapsed[title]
		header.Count = len(list)
		items = append(items, header)
		if !header.Collapsed {
			items = append(items, list...)
		}
	}
	addSection(SectionRecently, recent)
	addSection(SectionChannels, channels)
	addSection(SectionDMs, dms)
	addSection(SectionMpDMs, mpdms)

	c.ChannelItems = items
}

// reselect puts the selection back on the given channel ID if it's still
// visible (preferring the last copy, i.e. the home section), falling back to
// the first selectable row.
func (c *Channels) reselect(channelID string) {
	target := -1
	if channelID != "" {
		for i, item := range c.ChannelItems {
			if !item.IsHeader() && item.ID == channelID {
				target = i
			}
		}
	}
	if target < 0 {
		target = c.firstSelectable()
	}
	c.GotoPosition(target)
}

// hasSelectable reports whether any non-header row is visible.
func (c *Channels) hasSelectable() bool {
	for _, item := range c.ChannelItems {
		if !item.IsHeader() {
			return true
		}
	}
	return false
}

// ToggleCurrentSection collapses or expands the section the selection is in.
// A toggle that would leave no selectable rows at all is reverted, so the
// cursor can never be stranded on a header.
func (c *Channels) ToggleCurrentSection() {
	if !c.sectioned || len(c.ChannelItems) == 0 {
		return
	}

	var curID string
	if sel := c.GetSelectedChannel(); !sel.IsHeader() {
		curID = sel.ID
	}

	title := c.ChannelItems[c.currentSectionHeader()].Name
	c.collapsed[title] = !c.collapsed[title]
	c.rebuild()

	if !c.hasSelectable() {
		// Revert: hiding this section left nothing to select.
		c.collapsed[title] = !c.collapsed[title]
		c.rebuild()
	}

	c.reselect(curID)
}

// ExpandAll expands every collapsed section, keeping the selection in place.
func (c *Channels) ExpandAll() {
	if !c.sectioned {
		return
	}

	changed := false
	for title, hidden := range c.collapsed {
		if hidden {
			c.collapsed[title] = false
			changed = true
		}
	}
	if !changed {
		return
	}

	var curID string
	if len(c.ChannelItems) > 0 {
		if sel := c.GetSelectedChannel(); !sel.IsHeader() {
			curID = sel.ID
		}
	}
	c.rebuild()
	c.reselect(curID)
}

// MarkRecentlyOpened records that a channel was opened, moving it to the top of
// the Recently section, then rebuilds and keeps the cursor on that channel
// (preferring its home-section copy so navigation stays put).
func (c *Channels) MarkRecentlyOpened(channelID string) {
	ids := []string{channelID}
	for _, id := range c.recentIDs {
		if id != channelID {
			ids = append(ids, id)
		}
	}
	if len(ids) > maxRecent {
		ids = ids[:maxRecent]
	}
	c.recentIDs = ids

	c.rebuild()

	// Reselect by ID, preferring the last (home-section) copy so the cursor
	// doesn't jump up into the Recently duplicate.
	target := -1
	for i, item := range c.ChannelItems {
		if !item.IsHeader() && item.ID == channelID {
			target = i
		}
	}
	if target >= 0 {
		c.GotoPosition(target)
	}
}

// firstSelectable returns the index of the first non-header row (or 0).
func (c *Channels) firstSelectable() int {
	for i, item := range c.ChannelItems {
		if !item.IsHeader() {
			return i
		}
	}
	return 0
}

// lastSelectable returns the index of the last non-header row (or 0).
func (c *Channels) lastSelectable() int {
	for i := len(c.ChannelItems) - 1; i >= 0; i-- {
		if !c.ChannelItems[i].IsHeader() {
			return i
		}
	}
	return 0
}

// MarkAsRead clears the notification on the channel at the given rendered
// index, across every copy of it (Recently + home section) and the canonical
// entry.
func (c *Channels) MarkAsRead(index int) {
	if index < 0 || index >= len(c.ChannelItems) {
		return
	}
	c.setNotification(c.ChannelItems[index].ID, false)
}

func (c *Channels) MarkAsUnread(channelID string) {
	c.setNotification(channelID, true)
}

// setNotification updates the notification flag on all copies of a channel
// (rendered list + canonical list) so duplicated rows stay in sync.
func (c *Channels) setNotification(channelID string, on bool) {
	for i := range c.ChannelItems {
		if c.ChannelItems[i].ID == channelID {
			c.ChannelItems[i].Notification = on
		}
	}
	for i := range c.baseChannels {
		if c.baseChannels[i].ID == channelID {
			c.baseChannels[i].Notification = on
		}
	}
}

func (c *Channels) SetPresence(channelID string, presence string) {
	for i := range c.ChannelItems {
		if c.ChannelItems[i].ID == channelID {
			c.ChannelItems[i].Presence = presence
		}
	}
	for i := range c.baseChannels {
		if c.baseChannels[i].ID == channelID {
			c.baseChannels[i].Presence = presence
		}
	}
}

func (c *Channels) FindChannel(channelID string) int {
	var index int
	for i, channel := range c.ChannelItems {
		if channel.ID == channelID {
			index = i
			break
		}
	}
	return index
}

// SetSelectedChannel sets the SelectedChannel given the index
func (c *Channels) SetSelectedChannel(index int) {
	c.SelectedChannel = index
}

// Get SelectedChannel returns the ChannelItem that is currently selected
func (c *Channels) GetSelectedChannel() ChannelItem {
	return c.ChannelItems[c.SelectedChannel]
}

// MoveCursorUp moves to the previous selectable channel, skipping headers.
func (c *Channels) MoveCursorUp() {
	for i := c.SelectedChannel - 1; i >= 0; i-- {
		if !c.ChannelItems[i].IsHeader() {
			c.GotoPosition(i)
			return
		}
	}
}

// MoveCursorDown moves to the next selectable channel, skipping headers.
func (c *Channels) MoveCursorDown() {
	for i := c.SelectedChannel + 1; i < len(c.ChannelItems); i++ {
		if !c.ChannelItems[i].IsHeader() {
			c.GotoPosition(i)
			return
		}
	}
}

// pageSize is the number of visible rows in the channel list.
func (c *Channels) pageSize() int {
	n := c.List.InnerBounds().Max.Y - c.List.InnerBounds().Min.Y
	if n < 1 {
		n = 1
	}
	return n
}

// PageDown moves the selection down by roughly one visible page, counting only
// selectable rows (headers don't count and are skipped).
func (c *Channels) PageDown() {
	target, moved := c.SelectedChannel, 0
	for i := c.SelectedChannel + 1; i < len(c.ChannelItems) && moved < c.pageSize(); i++ {
		if !c.ChannelItems[i].IsHeader() {
			target = i
			moved++
		}
	}
	if target != c.SelectedChannel {
		c.GotoPosition(target)
	}
}

// PageUp moves the selection up by roughly one visible page, counting only
// selectable rows (headers don't count and are skipped).
func (c *Channels) PageUp() {
	target, moved := c.SelectedChannel, 0
	for i := c.SelectedChannel - 1; i >= 0 && moved < c.pageSize(); i-- {
		if !c.ChannelItems[i].IsHeader() {
			target = i
			moved++
		}
	}
	if target != c.SelectedChannel {
		c.GotoPosition(target)
	}
}

// currentSectionHeader returns the index of the header row for the section the
// selection is in (the nearest header at or before the selection).
func (c *Channels) currentSectionHeader() int {
	h := 0
	for i := 0; i <= c.SelectedChannel && i < len(c.ChannelItems); i++ {
		if c.ChannelItems[i].IsHeader() {
			h = i
		}
	}
	return h
}

// NextSection jumps the selection to the first item of the next section that
// has visible items (collapsed/empty sections are skipped). Stays put if
// there is none.
func (c *Channels) NextSection() {
	pastHeader := false
	for i := c.currentSectionHeader() + 1; i < len(c.ChannelItems); i++ {
		if c.ChannelItems[i].IsHeader() {
			pastHeader = true
			continue
		}
		if pastHeader {
			c.GotoPosition(i)
			return
		}
	}
}

// PrevSection jumps the selection to the first item of the nearest previous
// section that has visible items (collapsed/empty sections are skipped).
// Stays put if there is none.
func (c *Channels) PrevSection() {
	cur := c.currentSectionHeader()
	for h := cur - 1; h >= 0; h-- {
		if !c.ChannelItems[h].IsHeader() {
			continue
		}
		if h+1 < len(c.ChannelItems) && !c.ChannelItems[h+1].IsHeader() {
			c.GotoPosition(h + 1)
			return
		}
	}
}

// MoveCursorTop moves to the first selectable channel.
func (c *Channels) MoveCursorTop() {
	c.GotoPosition(c.firstSelectable())
}

// MoveCursorBottom moves to the last selectable channel.
func (c *Channels) MoveCursorBottom() {
	c.GotoPosition(c.lastSelectable())
}

// Search will search through the channels to find a channel,
// when a match has been found the selected channel will then
// be the channel that has been found
// Search fuzzy-matches channels by name. A leading sigil scopes the search to
// one message type: "#" channels, "@" DMs, "%" multi-person DMs; without a
// sigil everything is searched. Collapsed sections are expanded first so
// hidden conversations stay findable. A sigil with no term lists the whole
// type (e.g. "/%" browses all group DMs via n/N).
func (c *Channels) Search(term string) {
	c.SearchMatches = make([]int, 0)

	// Make collapsed items findable.
	c.ExpandAll()

	// Optional scope sigil filters by message type.
	var types []string
	switch {
	case strings.HasPrefix(term, "#"):
		types, term = []string{ChannelTypeChannel, ChannelTypeGroup}, term[1:]
	case strings.HasPrefix(term, "@"):
		types, term = []string{ChannelTypeIM}, term[1:]
	case strings.HasPrefix(term, "%"):
		types, term = []string{ChannelTypeMpIM}, term[1:]
	}

	// Match by row index (skipping section headers) so duplicated channel
	// names in the Recently section don't collapse to a single match.
	for i, item := range c.ChannelItems {
		if item.IsHeader() {
			continue
		}
		if types != nil {
			ok := false
			for _, t := range types {
				if item.Type == t {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		if term == "" || fuzzy.MatchFold(term, item.Name) {
			c.SearchMatches = append(c.SearchMatches, i)
		}
	}

	if len(c.SearchMatches) > 0 {
		c.GotoPositionSearch(0)
		c.SearchPosition = 0
	}
}

// GotoPosition is used by to automatically scroll to a specific
// location in the channels component
func (c *Channels) GotoPosition(newPos int) {

	// Is the new position in range of the current view?
	minRange := c.Offset
	maxRange := c.Offset + (c.List.InnerBounds().Max.Y - 2)

	if newPos < minRange {
		// newPos is above, we need to scroll up.
		c.SetSelectedChannel(newPos)

		// How much do we need to scroll to get it into range?
		c.Offset = c.Offset - (minRange - newPos)
	} else if newPos > maxRange {
		// newPos is below, we need to scroll down
		c.SetSelectedChannel(newPos)

		// How much do we need to scroll to get it into range?
		c.Offset = c.Offset + (newPos - maxRange)
	} else {
		// newPos is inside range
		c.SetSelectedChannel(newPos)
	}

	// Set cursor to correct position
	c.CursorPosition = (newPos - c.Offset) + 1
}

// GotoPosition is used by the search functionality to automatically
// scroll to a specific location in the channels component
func (c *Channels) GotoPositionSearch(position int) {
	newPos := c.SearchMatches[position]
	c.GotoPosition(newPos)
}

// SearchNext allows us to cycle through the c.SearchMatches
func (c *Channels) SearchNext() {
	newPosition := c.SearchPosition + 1
	if newPosition <= len(c.SearchMatches)-1 {
		c.GotoPositionSearch(newPosition)
		c.SearchPosition = newPosition
	}
}

// SearchPrev allows us to cycle through the c.SearchMatches
func (c *Channels) SearchPrev() {
	newPosition := c.SearchPosition - 1
	if newPosition >= 0 {
		c.GotoPositionSearch(newPosition)
		c.SearchPosition = newPosition
	}
}

// Jump to the first channel with a notification
func (c *Channels) Jump() {
	for i, channel := range c.ChannelItems {
		if channel.Notification {
			c.GotoPosition(i)
			break
		}
	}
}
