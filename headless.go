package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/iampoundcake/slack-term/context"
	"github.com/iampoundcake/slack-term/service"
)

// runSend posts a single message to a channel (and, if given, a thread) then
// exits. It posts as the authenticated user.
//
// Usage: slack-term send <channel-id> <message> [thread-ts]
func runSend(args []string) {
	if len(args) < 2 {
		log.Fatal("usage: slack-term send <channel-id> <message> [thread-ts]")
	}
	channel, message := args[0], args[1]

	cfg, err := context.LoadConfig(flgConfig, flgToken)
	if err != nil {
		log.Fatal(err)
	}

	svc, err := service.NewSlackService(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if len(args) >= 3 && args[2] != "" {
		err = svc.SendReply(channel, args[2], message)
	} else {
		err = svc.SendMessage(channel, message)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// streamMessage is the JSON shape emitted to stdout for each incoming message.
type streamMessage struct {
	Channel   string `json:"channel"`
	User      string `json:"user"`
	Text      string `json:"text"`
	Timestamp string `json:"ts"`
	ThreadTS  string `json:"thread_ts,omitempty"`
}

// runStream polls a channel for new messages and prints each as a line of JSON
// (JSONL) on stdout, so other scripts or agents can consume the feed.
//
// Usage: slack-term stream <channel-id>
func runStream(args []string) {
	if len(args) < 1 {
		log.Fatal("usage: slack-term stream <channel-id>")
	}
	channelID := args[0]

	cfg, err := context.LoadConfig(flgConfig, flgToken)
	if err != nil {
		log.Fatal(err)
	}

	svc, err := service.NewSlackService(cfg)
	if err != nil {
		log.Fatal(err)
	}

	out := bufio.NewWriter(os.Stdout)
	enc := json.NewEncoder(out)

	// Start from now, so we only emit messages that arrive from here on.
	since := fmt.Sprintf("%d.000000", time.Now().Unix())
	for {
		time.Sleep(2 * time.Second)

		_, raw, err := svc.GetMessagesSince(channelID, since)
		if err != nil || len(raw) == 0 {
			continue
		}
		since = raw[len(raw)-1].Timestamp

		for _, m := range raw {
			enc.Encode(streamMessage{
				Channel:   channelID,
				User:      m.User,
				Text:      m.Text,
				Timestamp: m.Timestamp,
				ThreadTS:  m.ThreadTimestamp,
			})
		}
		out.Flush()
	}
}
