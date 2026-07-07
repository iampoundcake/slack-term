package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/OpenPeeDeeP/xdg"
	"github.com/erroneousboat/termui"
	termbox "github.com/nsf/termbox-go"

	"github.com/iampoundcake/slack-term/context"
	"github.com/iampoundcake/slack-term/handlers"
)

const (
	VERSION = "master"
	USAGE   = `NAME:
    slack-term - slack client for your terminal

USAGE:
    slack-term -config [path-to-config]

VERSION:
    %s

WEBSITE:
    https://github.com/iampoundcake/slack-term

GLOBAL OPTIONS:
   -config [path-to-config-file]
   -token [slack-user-token]
   -debug
   -help, -h

SUBCOMMANDS:
   stream [channel-id]            poll a channel and print new messages as JSONL
   send [channel-id] [message]    post a message (optionally [thread-ts] to reply)
`
)

var (
	flgConfig string
	flgToken  string
	flgDebug  bool
	flgUsage  bool
)

func init() {

	// Find the default config file
	configFile := xdg.New("slack-term", "").QueryConfig("config")

	// Parse flags
	flag.StringVar(
		&flgConfig,
		"config",
		configFile,
		"location of config file",
	)

	flag.StringVar(
		&flgToken,
		"token",
		"",
		"the slack user token (xoxp-...)",
	)

	flag.BoolVar(
		&flgDebug,
		"debug",
		false,
		"turn on debugging",
	)

	flag.Usage = func() {
		fmt.Printf(USAGE, VERSION)
	}

	flag.Parse()
}

func main() {
	// Headless subcommands run without the terminal user interface, sharing
	// the same config/token resolution and Slack service as the TUI.
	switch flag.Arg(0) {
	case "send":
		runSend(flag.Args()[1:])
		return
	case "stream":
		runStream(flag.Args()[1:])
		return
	}

	// Start terminal user interface
	err := termui.Init()
	if err != nil {
		log.Fatal(err)
	}
	defer termui.Close()

	// Create custom event stream for termui because
	// termui's one has data race conditions with its
	// event handling. We're circumventing it here until
	// it has been fixed.
	customEvtStream := &termui.EvtStream{
		Handlers: make(map[string]func(termui.Event)),
	}
	termui.DefaultEvtStream = customEvtStream

	// Create context
	usage := fmt.Sprintf(USAGE, VERSION)
	ctx, err := context.CreateAppContext(
		flgConfig, flgToken, flgDebug, VERSION, usage,
	)
	if err != nil {
		termbox.Close()
		log.Println(err)
		os.Exit(0)
	}

	// Initialize handlers
	handlers.Initialize(ctx)

	termui.Loop()
}
