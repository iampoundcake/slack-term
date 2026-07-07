package context

import (
	"errors"
	"net/http"
	_ "net/http/pprof"
	"os"

	"github.com/0xAX/notificator"
	"github.com/erroneousboat/termui"
	termbox "github.com/nsf/termbox-go"

	"github.com/iampoundcake/slack-term/config"
	"github.com/iampoundcake/slack-term/service"
	"github.com/iampoundcake/slack-term/views"
)

const (
	CommandMode = "command"
	InsertMode  = "insert"
	SearchMode  = "search"

	ChatFocus = iota
	ThreadFocus
)

type AppContext struct {
	Version    string
	Usage      string
	EventQueue chan termbox.Event
	Service    *service.SlackService
	Body       *termui.Grid
	View       *views.View
	Config     *config.Config
	Debug      bool
	Mode       string
	Focus      int
	Notify     *notificator.Notificator
}

// LoadConfig loads the config file and resolves the Slack user token, giving
// precedence to the config file, then the command-line flag, then the
// environment variable. It is shared by the interactive TUI and the headless
// (stream/send) entry points so token resolution stays consistent.
func LoadConfig(flgConfig, flgToken string) (*config.Config, error) {
	cfg, err := config.NewConfig(flgConfig)
	if err != nil {
		return nil, err
	}

	// User token: config file > flag > environment
	if cfg.SlackToken == "" {
		if flgToken != "" {
			cfg.SlackToken = flgToken
		} else {
			cfg.SlackToken = os.Getenv("SLACK_TOKEN")
		}
	}

	return cfg, nil
}

// CreateAppContext creates an application context which can be passed
// and referenced througout the application
func CreateAppContext(flgConfig string, flgToken string, flgDebug bool, version string, usage string) (*AppContext, error) {
	if flgDebug {
		go func() {
			http.ListenAndServe(":6060", nil)
		}()
	}

	// Loading screen
	views.Loading()

	// Load config and resolve token
	config, err := LoadConfig(flgConfig, flgToken)
	if err != nil {
		return nil, err
	}

	// Create desktop notifier
	var notify *notificator.Notificator
	if config.Notify != "" {
		notify = notificator.New(notificator.Options{AppName: "slack-term"})
		if notify == nil {
			return nil, errors.New(
				"desktop notifications are not supported for your OS",
			)
		}
	}

	// Create Service
	svc, err := service.NewSlackService(config)
	if err != nil {
		return nil, err
	}

	// Create the main view
	view, err := views.CreateView(config, svc)
	if err != nil {
		return nil, err
	}

	threads := len(view.Threads.ChannelItems) > 0
	availHeight := termui.TermHeight() - view.Input.Par.Height
	columns := views.BuildColumns(view, config, threads, flgDebug, availHeight)

	termui.Body.AddRows(
		termui.NewRow(columns...),
		termui.NewRow(
			termui.NewCol(config.SidebarWidth, 0, view.Mode),
			termui.NewCol(config.MainWidth, 0, view.Input),
		),
	)

	termui.Body.Align()
	termui.Render(termui.Body)

	return &AppContext{
		Version:    version,
		Usage:      usage,
		EventQueue: make(chan termbox.Event, 20),
		Service:    svc,
		Body:       termui.Body,
		View:       view,
		Config:     config,
		Debug:      flgDebug,
		Mode:       CommandMode,
		Focus:      ChatFocus,
		Notify:     notify,
	}, nil
}
