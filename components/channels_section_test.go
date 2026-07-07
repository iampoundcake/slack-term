package components

import "testing"

func ci(id, typ string) ChannelItem { return ChannelItem{ID: id, Name: id, Type: typ} }

func TestSectioningAndSkipNav(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{
		ci("pub1", ChannelTypeChannel),
		ci("dm1", ChannelTypeIM),
		ci("mp1", ChannelTypeMpIM),
		ci("priv1", ChannelTypeGroup),
		ci("dm2", ChannelTypeIM),
	})
	c.ExpandAll() // MPDMs start collapsed by default; this test checks full layout

	// Expected grouped order with headers.
	want := []struct {
		hdr  bool
		name string
	}{
		{true, "Channels"},
		{false, "pub1"},
		{false, "priv1"},
		{true, "DMs"},
		{false, "dm1"},
		{false, "dm2"},
		{true, "Multi-person DMs"},
		{false, "mp1"},
	}
	if len(c.ChannelItems) != len(want) {
		t.Fatalf("got %d rows, want %d: %+v", len(c.ChannelItems), len(want), c.ChannelItems)
	}
	for i, w := range want {
		it := c.ChannelItems[i]
		if it.IsHeader() != w.hdr || it.Name != w.name {
			t.Errorf("row %d = {hdr:%v name:%q}, want {hdr:%v name:%q}", i, it.IsHeader(), it.Name, w.hdr, w.name)
		}
	}

	// Selection starts on the first real row (pub1 at index 1).
	if c.SelectedChannel != 1 {
		t.Fatalf("initial SelectedChannel=%d, want 1", c.SelectedChannel)
	}

	// pub1(1) -> priv1(2) -> skip "DMs" header(3) -> dm1(4).
	c.MoveCursorDown()
	if c.SelectedChannel != 2 {
		t.Fatalf("after 1 down: %d, want 2", c.SelectedChannel)
	}
	c.MoveCursorDown()
	if c.SelectedChannel != 4 {
		t.Fatalf("down should skip DMs header to index 4, got %d (%q)", c.SelectedChannel, c.ChannelItems[c.SelectedChannel].Name)
	}

	// Back up should skip the header again: dm1(4) -> priv1(2).
	c.MoveCursorUp()
	if c.SelectedChannel != 2 {
		t.Fatalf("up should skip header to index 2, got %d", c.SelectedChannel)
	}

	// GetSelectedChannel must never return a header.
	if c.GetSelectedChannel().IsHeader() {
		t.Errorf("selected a header row")
	}
}

func TestPagingSkipsHeadersAndClamps(t *testing.T) {
	c := CreateChannelsComponent(30) // tall list, few items
	c.SetChannels([]ChannelItem{
		ci("pub0", ChannelTypeChannel),
		ci("pub1", ChannelTypeChannel),
		ci("dm1", ChannelTypeIM), // in a later section, behind a header
	})

	c.PageDown()
	if c.SelectedChannel != c.lastSelectable() {
		t.Errorf("PageDown landed on %d, want last selectable %d", c.SelectedChannel, c.lastSelectable())
	}
	if c.GetSelectedChannel().IsHeader() {
		t.Errorf("PageDown landed on a header")
	}

	c.PageUp()
	if c.SelectedChannel != c.firstSelectable() {
		t.Errorf("PageUp landed on %d, want first selectable %d", c.SelectedChannel, c.firstSelectable())
	}
}

func TestSectionJump(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{
		ci("pub0", ChannelTypeChannel),
		ci("pub1", ChannelTypeChannel),
		ci("dm0", ChannelTypeIM),
		ci("mp0", ChannelTypeMpIM),
	})
	c.ExpandAll() // MPDMs start collapsed by default; this test needs mp0 visible
	// Rows: [Channels]0 pub0(1) pub1(2) [DMs]3 dm0(4) [Multi-person DMs]5 mp0(6)

	if c.SelectedChannel != 1 {
		t.Fatalf("start at %d, want 1", c.SelectedChannel)
	}

	c.NextSection() // -> first item of DMs (index 4)
	if c.ChannelItems[c.SelectedChannel].ID != "dm0" {
		t.Fatalf("NextSection -> %q, want dm0", c.ChannelItems[c.SelectedChannel].ID)
	}

	c.NextSection() // -> first item of Multi-person DMs (mp0)
	if c.ChannelItems[c.SelectedChannel].ID != "mp0" {
		t.Fatalf("NextSection -> %q, want mp0", c.ChannelItems[c.SelectedChannel].ID)
	}

	c.NextSection() // already last section -> stays on mp0
	if c.ChannelItems[c.SelectedChannel].ID != "mp0" {
		t.Errorf("NextSection past end moved to %q, want to stay on mp0", c.ChannelItems[c.SelectedChannel].ID)
	}

	c.PrevSection() // -> first item of DMs (dm0)
	if c.ChannelItems[c.SelectedChannel].ID != "dm0" {
		t.Fatalf("PrevSection -> %q, want dm0", c.ChannelItems[c.SelectedChannel].ID)
	}

	c.PrevSection() // -> first item of Channels (pub0)
	if c.ChannelItems[c.SelectedChannel].ID != "pub0" {
		t.Errorf("PrevSection -> %q, want pub0", c.ChannelItems[c.SelectedChannel].ID)
	}
}

func TestRecentlyOpened(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{
		ci("pub1", ChannelTypeChannel),
		ci("dm1", ChannelTypeIM),
	})

	c.MarkRecentlyOpened("dm1")

	// Recently section appears on top with dm1.
	if !c.ChannelItems[0].IsHeader() || c.ChannelItems[0].Name != "Recently" {
		t.Fatalf("row 0 = %+v, want Recently header", c.ChannelItems[0])
	}
	if c.ChannelItems[1].ID != "dm1" {
		t.Errorf("row 1 = %q, want dm1 in Recently", c.ChannelItems[1].ID)
	}

	// Selection should land on the home-section copy, not the Recently dup.
	last := -1
	for i, it := range c.ChannelItems {
		if !it.IsHeader() && it.ID == "dm1" {
			last = i
		}
	}
	if c.SelectedChannel != last || c.SelectedChannel == 1 {
		t.Errorf("SelectedChannel=%d, want home-section copy %d (not Recently dup at 1)", c.SelectedChannel, last)
	}
}

func TestMpDMsCollapsedByDefault(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{
		ci("pub0", ChannelTypeChannel),
		ci("mp0", ChannelTypeMpIM),
		ci("mp1", ChannelTypeMpIM),
	})

	var header ChannelItem
	found := false
	for _, it := range c.ChannelItems {
		if it.ID == "mp0" || it.ID == "mp1" {
			t.Errorf("mpdm item %q visible despite collapsed default", it.ID)
		}
		if it.IsHeader() && it.Name == SectionMpDMs {
			header, found = it, true
		}
	}
	if !found {
		t.Fatal("no Multi-person DMs header")
	}
	if !header.Collapsed || header.Count != 2 {
		t.Errorf("header = {Collapsed:%v Count:%d}, want {true 2}", header.Collapsed, header.Count)
	}

	c.ExpandAll()
	if idx := c.FindChannel("mp0"); c.ChannelItems[idx].ID != "mp0" {
		t.Errorf("mp0 not visible after ExpandAll")
	}
}

func TestToggleCurrentSection(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{
		ci("pub0", ChannelTypeChannel),
		ci("dm0", ChannelTypeIM),
	})

	// Cursor starts on pub0 (Channels section); collapse it.
	c.ToggleCurrentSection()
	for _, it := range c.ChannelItems {
		if it.ID == "pub0" {
			t.Fatal("pub0 still visible after collapsing its section")
		}
	}
	// Selection must fall to a real row (dm0), never a header.
	if sel := c.GetSelectedChannel(); sel.IsHeader() || sel.ID != "dm0" {
		t.Errorf("selection after collapse = %+v, want dm0", sel)
	}

	// Guard: collapsing the only remaining section must revert.
	c.ToggleCurrentSection() // attempt to collapse DMs (last visible section)
	if sel := c.GetSelectedChannel(); sel.IsHeader() {
		t.Errorf("selection stranded on header: %+v", sel)
	}
	if !c.hasSelectable() {
		t.Error("no selectable rows left; collapse should have reverted")
	}
}

func TestScopedSearch(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{
		ci("general", ChannelTypeChannel),
		ci("gene", ChannelTypeIM),
		ci("genevieve, bob", ChannelTypeMpIM), // starts hidden (collapsed default)
	})

	names := func() []string {
		var out []string
		for _, i := range c.SearchMatches {
			out = append(out, c.ChannelItems[i].Name)
		}
		return out
	}

	c.Search("#gen")
	if got := names(); len(got) != 1 || got[0] != "general" {
		t.Errorf("#gen matched %v, want [general]", got)
	}
	c.Search("@gen")
	if got := names(); len(got) != 1 || got[0] != "gene" {
		t.Errorf("@gen matched %v, want [gene]", got)
	}
	// %-scope must find the mpdm even though its section started collapsed.
	c.Search("%gen")
	if got := names(); len(got) != 1 || got[0] != "genevieve, bob" {
		t.Errorf("%%gen matched %v, want [genevieve, bob]", got)
	}
	c.Search("gen")
	if got := names(); len(got) != 3 {
		t.Errorf("unscoped gen matched %v, want all 3", got)
	}
}

func TestThreadsStayUnsectioned(t *testing.T) {
	th := CreateThreadsComponent(30)
	th.SetChannels([]ChannelItem{
		ci("parent", ChannelTypeIM), // parent message first, IM-typed
		ci("reply1", ChannelTypeGroup),
		ci("reply2", ChannelTypeGroup),
	})

	if len(th.ChannelItems) != 3 {
		t.Fatalf("threads got %d rows, want 3 (no headers)", len(th.ChannelItems))
	}
	for i, want := range []string{"parent", "reply1", "reply2"} {
		if th.ChannelItems[i].IsHeader() || th.ChannelItems[i].ID != want {
			t.Errorf("threads row %d = %+v, want %s in original order", i, th.ChannelItems[i], want)
		}
	}
}

func TestSetNotificationSyncsCopies(t *testing.T) {
	c := CreateChannelsComponent(30)
	c.SetChannels([]ChannelItem{ci("dm1", ChannelTypeIM)})
	c.MarkRecentlyOpened("dm1") // now dm1 appears twice (Recently + DMs)

	c.MarkAsUnread("dm1")
	copies := 0
	for _, it := range c.ChannelItems {
		if it.ID == "dm1" {
			copies++
			if !it.Notification {
				t.Errorf("a dm1 copy did not get the unread flag")
			}
		}
	}
	if copies < 2 {
		t.Fatalf("expected dm1 to appear in 2 sections, saw %d", copies)
	}
}
