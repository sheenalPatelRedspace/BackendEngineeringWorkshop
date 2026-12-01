# BackendEngineeringWorkshop
Hands-on Backend Engineering workshop using Go, Docker, databases and distributed systems

# Chapter 1: Wikipedia recent changes

A small Go service that reads the live Wikimedia "recent changes" stream and keeps
simple statistics in memory. It uses only the Go standard library.

## What it does

- Listens on port `7000`.
- Connects to <https://stream.wikimedia.org/v2/stream/recentchange> in the background.
- Reads each event, keeps a few counters, and serves them over HTTP.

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

From this folder:

```bash
go run .
```

Then in another terminal:

```bash
curl localhost:7000/status
curl localhost:7000/stats
```

Stop it with `Ctrl+C`.

## Test it

```bash
go test -v -race .
```

`-race` turns on Go's race detector, which reports unsafe access to shared data.

## How it works

1. `main` starts the stream reader in its own goroutine, then starts the web server.
2. The reader reads the stream line by line. Lines starting with `data:` hold the JSON.
3. Each event is parsed into a `RecentChange` and added to the shared `Stats`.
4. `Stats` is protected by a `sync.Mutex`, because the reader goroutine writes to it
   while HTTP request goroutines read from it.
5. `/stats` takes a copy (a snapshot) of the numbers while holding the lock, releases
   it, and only then encodes the copy as JSON. The server counts map is copied too, so
   a slow client can never block the reader or race with it.



# Chapter 2: Docker