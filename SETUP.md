# slack-term setup (user-token model)

This build authenticates as **you** with a Slack **user token** (`xoxp-...`),
so it behaves like your own Slack account: it lists every conversation you're
in and posts messages **as you**. New messages are picked up by polling the
channel you're viewing (~2s), because user tokens can't use Slack's real-time
Socket Mode.

| Token | Prefix | Purpose |
|-------|--------|---------|
| User token | `xoxp-` | Acts as you: read all your conversations, post as you |

No bot token, no app-level token, no channel invites needed.

---

## 1. Get a user token

You attach **user** scopes to a Slack app and install it; the install grants a
user token that acts on your behalf.

1. Go to <https://api.slack.com/apps> and open your app (or create one — from
   scratch is fine, no manifest needed).
2. **OAuth & Permissions → Scopes → User Token Scopes** → add:
   - `channels:history`, `channels:read`
   - `groups:history`, `groups:read`
   - `im:history`, `im:read`
   - `mpim:history`, `mpim:read`
   - `users:read`
   - `chat:write`
   - `search:read` *(optional)*
3. **Install / Reinstall to Workspace** (top of the same page) and approve.
4. Copy the **User OAuth Token** — it starts with `xoxp-`.
   (That's the *User* token, not the *Bot* token `xoxb-`.)

## 2. Put it in the config

Edit `~/Library/Application Support/slack-term/config`:

```json
{
  "slack_token": "xoxp-your-user-token"
}
```

Then lock it down (it holds a credential):

```sh
chmod 600 ~/Library/Application\ Support/slack-term/config
```

You can also pass `-token xoxp-...` or set `SLACK_TOKEN`; the config file wins,
then the flag, then the env var.

---

## Usage

**Interactive TUI:**

```sh
slack-term
```

Keys: `j`/`k` move between channels · `Ctrl-f`/`Ctrl-b` page the channel list
down/up · `}`/`{` jump to the next/previous section (message type) · `z`
collapse/expand the section you're in · `Z` expand all sections · `g`/`G`
top/bottom · `/` search channels · `i` insert mode (type,
`Enter` sends, `Esc` back) · `PageUp`/`PageDown` (or `Ctrl-u`/`Ctrl-d`) scroll
the message pane · `q` quit · `F1` help.

### Navigating the rail

- **Group DMs get friendly names** — Slack's internal `mpdm-joe--alice--bob-1`
  renders as `alice, bob` (your own name is dropped), and search matches those
  member names.
- **Multi-person DMs start collapsed** — the section shows as
  `▸ MULTI-PERSON DMS (150)`. Press `Z` to expand everything, or `z` inside a
  section to collapse/expand it. Recently-opened group DMs still surface in
  the Recently section while collapsed.
- **Scoped search** — after `/`, a leading sigil narrows the search to one
  message type: `#term` channels only, `@term` DMs only, `%term` group DMs
  only. A sigil alone (e.g. `%`) lists that whole type; cycle hits with
  `n`/`N`. Search auto-expands collapsed sections so nothing is unfindable.

**Headless send** — post one message as you and exit:

```sh
slack-term send C0123 "deploy finished"          # to a channel
slack-term send C0123 "on it" 1720358400.000100  # reply in a thread
```

**Headless stream** — poll a channel and emit new messages as JSONL:

```sh
slack-term stream C0123
# {"channel":"C0123","user":"U0456","text":"hello","ts":"1720358400.000100"}
```

---

## The Messages rail

The left rail ("Messages") groups conversations under section headers:
**Recently** (channels you've opened this session, newest first), **Channels**
(public + private), **DMs** (1:1), and **Multi-person DMs**. Headers are just
dividers — `j`/`k` skip over them. Empty sections are hidden. The Recently
section is in-memory and resets when you quit.

## Layout & widths

The screen is a 12-column grid: **Messages** rail (`sidebar_width`), the chat
pane (the remainder), and a right column (`threads_width`). The right column
shows a persistent **Shortcuts** cheatsheet; when the current channel has
threads, the **Threads** panel stacks underneath it.

```json
{
  "sidebar_width": 3,   // Messages rail, 1–11
  "threads_width": 3    // Shortcuts / Threads column
}
```

Chat width = `12 − sidebar_width − threads_width`. Widen either side panel and
the chat narrows to match. Changes apply on relaunch.

## Theming

Colors live under `theme` in the config. The terminal palette is limited to
eight names — `black red green yellow blue magenta cyan white` — plus the
modifiers `bold`, `underline`, `reverse` (comma-separated, e.g. `fg-cyan,bold`).

- `theme.view` values are bare names (`white`, `cyan`, `green,bold`).
- `theme.message` / `theme.channel` values use the `fg-` prefix
  (`fg-cyan`, `fg-yellow,bold`).

Message body tokens are colored individually (this build adds that):

| Key | Colors |
|-----|--------|
| `message.name` | usernames — `colorize` gives each person a distinct auto color |
| `message.time` | timestamps |
| `message.thread` | thread markers |
| `message.text` | default body text |
| `message.mention` | `@mentions` in the body |
| `message.link` | URLs and `<links>` |
| `message.code` | `` `inline code` `` and ```` ```blocks``` ```` |

An empty string for `mention`/`link`/`code` falls back to the default text style.

## Notes / limitations

- **Live updates are polled**, ~2s, and only for the channel you're currently
  viewing. Messages in other channels are seen when you switch to them; there's
  no live cross-channel unread/notification sweep (that would mean polling every
  channel and is a possible follow-up).
- **Thread replies** load when you open a channel; the live poll adds
  top-level messages.
- The token acts as you — treat the config file like a password (hence
  `chmod 600`). Revoke it anytime by reinstalling/rotating the app's token.
