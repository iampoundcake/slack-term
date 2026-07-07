package views

import (
	"github.com/erroneousboat/termui"

	"github.com/iampoundcake/slack-term/components"
	"github.com/iampoundcake/slack-term/config"
	"github.com/iampoundcake/slack-term/service"
)

type View struct {
	Config     *config.Config
	Input      *components.Input
	Chat       *components.Chat
	Channels   *components.Channels
	Threads    *components.Threads
	Cheatsheet *components.Cheatsheet
	Mode       *components.Mode
	Debug      *components.Debug
}

func CreateView(config *config.Config, svc *service.SlackService) (*View, error) {
	// Create Input component
	input := components.CreateInputComponent()

	// Channels: create the component
	sideBarHeight := termui.TermHeight() - input.Par.Height
	channels := components.CreateChannelsComponent(sideBarHeight)

	// Channels: fill the component
	slackChans, err := svc.GetChannels()
	if err != nil {
		return nil, err
	}

	// Channels: set channels in component
	channels.SetChannels(slackChans)

	// Threads: create component
	threads := components.CreateThreadsComponent(sideBarHeight)

	// Chat: create the component
	chat := components.CreateChatComponent(input.Par.Height)

	// Chat: per-token body styles from the theme
	chat.StyleMention = config.Theme.Message.Mention
	chat.StyleLink = config.Theme.Message.Link
	chat.StyleCode = config.Theme.Message.Code

	// Chat: fill the component
	msgs, thr, err := svc.GetMessages(
		channels.ChannelItems[channels.SelectedChannel].ID,
		chat.GetMaxItems(),
	)
	if err != nil {
		return nil, err
	}

	// Chat: set messages in component
	chat.SetMessages(msgs)

	chat.SetBorderLabel(
		channels.ChannelItems[channels.SelectedChannel].GetChannelName(),
	)

	// Threads: set threads in component
	if len(thr) > 0 {

		// Make the first thread the current Channel
		threads.SetChannels(
			append(
				[]components.ChannelItem{channels.GetSelectedChannel()},
				thr...,
			),
		)
	}

	// Debug: create the component
	debug := components.CreateDebugComponent(input.Par.Height)

	// Cheatsheet: persistent shortcuts panel
	cheatsheet := components.CreateCheatsheetComponent()

	// Mode: create the component
	mode := components.CreateModeComponent()

	view := &View{
		Config:     config,
		Input:      input,
		Channels:   channels,
		Threads:    threads,
		Cheatsheet: cheatsheet,
		Chat:       chat,
		Mode:       mode,
		Debug:      debug,
	}

	return view, nil
}

// BuildColumns builds the top-row columns of the layout: the Channels rail, the
// Chat pane, and the right column. The right column always shows the persistent
// Cheatsheet; when a channel has threads, the Threads panel stacks beneath it.
// (Debug mode keeps its original developer layout without the cheatsheet.)
func BuildColumns(v *View, cfg *config.Config, threads, debug bool, availHeight int) []*termui.Row {
	cols := []*termui.Row{
		termui.NewCol(cfg.SidebarWidth, 0, v.Channels),
	}

	if debug {
		if threads {
			cols = append(cols,
				termui.NewCol(cfg.MainWidth-cfg.ThreadsWidth-3, 0, v.Chat),
				termui.NewCol(cfg.ThreadsWidth, 0, v.Threads),
				termui.NewCol(3, 0, v.Debug),
			)
		} else {
			cols = append(cols,
				termui.NewCol(cfg.MainWidth-5, 0, v.Chat),
				termui.NewCol(cfg.MainWidth-6, 0, v.Debug),
			)
		}
		return cols
	}

	// Chat always yields the right column's width to the cheatsheet.
	cols = append(cols, termui.NewCol(cfg.MainWidth-cfg.ThreadsWidth, 0, v.Chat))

	if threads {
		// Cheatsheet on top at its natural height; threads fill the rest.
		v.Cheatsheet.SetHeight(v.Cheatsheet.ContentHeight())
		threadsHeight := availHeight - v.Cheatsheet.ContentHeight()
		if threadsHeight < 3 {
			threadsHeight = 3
		}
		v.Threads.List.Height = threadsHeight
		cols = append(cols, termui.NewCol(cfg.ThreadsWidth, 0, v.Cheatsheet, v.Threads))
	} else {
		// Cheatsheet fills the whole right column.
		v.Cheatsheet.SetHeight(availHeight)
		cols = append(cols, termui.NewCol(cfg.ThreadsWidth, 0, v.Cheatsheet))
	}

	return cols
}

func (v *View) Refresh() {
	termui.Render(
		v.Input,
		v.Chat,
		v.Channels,
		v.Threads,
		v.Mode,
	)
}
