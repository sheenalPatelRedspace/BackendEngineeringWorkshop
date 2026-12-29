# BackendEngineeringWorkshop
Hands-on Backend Engineering workshop using Go, Docker, databases and distributed systems

# Chapter 1: Wikipedia recent changes

A small Go service that reads the live Wikimedia "recent changes" stream and keeps
simple statistics in memory. It uses only the Go standard library.

## What it does

- Listens on port `7000`.
- Connects to <https://stream.wikimedia.org/v2/stream/recentchange> in the background.
- Reads each event, keeps a few counters, and serves them over HTTP.
- If the stream fails or the server closes it, waits 5 seconds and connects again.

## Project layout

```
ch1-wikipedia/
  .env.example                 # example settings (committed); copy to .env
  cmd/wikistats/main.go        # wiring only: starts the stream and the server
  internal/config/config.go    # reads .env and environment variables, checks each value
  internal/stats/change.go     # RecentChange: one event
  internal/stats/stats.go      # Stats, Record, Snapshot
  internal/stream/consumer.go  # connects, reconnects, reads and parses lines
  internal/api/handlers.go     # /status and /stats handlers
```

## Endpoints

| Endpoint      | What it returns                                |
| ------------- | ---------------------------------------------- |
| `GET /status` | A short text message showing the server is up. |
| `GET /stats`  | The current statistics as JSON.                |

Example:

```bash
curl -i localhost:7000/stats
```

```json
{
  "message_count": 798,
  "distinct_users": 190,
  "bots": 297,
  "non_bots": 501,
  "server_counts": {
    "https://commons.wikimedia.org": 194,
    "https://en.wikipedia.org": 161
  }
}
```

## Statistics

- **message_count**: events consumed so far.
- **distinct_users**: different users seen.
- **bots / non_bots**: events made by bots and by humans.
- **server_counts**: events per Wikimedia server URL.

## Run it

From ch1-wikipedia folder:

```bash
go run ./cmd/wikistats
```

The settings come from environment variables: `SERVER_PORT`, `WIKI_URL` and
`WIKI_USER_AGENT`. If a `.env` file exists in this folder, its values are used for any
variable not already set. Copy `.env.example` to `.env` and put your own contact in
`WIKI_USER_AGENT`. `.env` is listed in `.gitignore`, so it stays out of the repo. The
program stops at startup if one of the three is missing or empty.

Then in another terminal:

```bash
curl localhost:7000/status
curl localhost:7000/stats
```

Stop it with `Ctrl+C`.

## Test it

```bash
go test -v -race ./...
```

`-race` turns on Go's race detector, which reports unsafe access to shared data.

## How it works

1. `main` loads the settings, starts `stream.ConsumeStream` in its own goroutine, then starts the web server.
2. `ConsumeStream` connects, reads the stream line by line, and reconnects after 5 seconds if the connection fails or closes.
3. Lines starting with `data:` hold the JSON. `parseLine` turns one into a `RecentChange`, and `handleLine` passes it to `Record`.
4. `Stats` is protected by a `sync.Mutex`, because the stream goroutine writes to it
   while HTTP request goroutines read from it.
5. `Snapshot` takes a copy of the numbers while holding the lock, releases it, and
   only then the handler encodes the copy as JSON. The server counts map is copied too, so
   a slow client can never block the stream or race with it.



# Chapter 2: Docker