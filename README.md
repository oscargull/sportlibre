# SportLibre

**English** · [Español](README.es.md)

Your own frontend for watching sports. It reads the day's matches from Rojadirecta, finds the video inside whatever page each link leads to, and plays it in a clean interface, without opening the original page in your browser.

The idea comes from [SafeTwitch](https://codeberg.org/SafeTwitch/safetwitch), which does the same with Twitch: your server talks to the site, and you only talk to your server. This is smaller and has a problem SafeTwitch doesn't, because here every link leads to a different page.

![Home page with the day's matches grouped by sport and competition](docs/home.png)

## How it works

```mermaid
flowchart TB
  R[Rojadirecta] -->|HTML| E["/api/events"]
  E --> H[Home: matches by sport]
  H -->|you pick one| V["/api/resolve"]
  V --> C[Headless Chromium<br/>opens the player page]
  C -->|first .m3u8 it requests| V
  V --> P[hls.js in your browser]
  P <-->|playlist and segments| X["/api/proxy"]
  X <--> N[Video CDN]
```

Player pages build the video address with JavaScript and it expires quickly, so reading the HTML is not enough. The backend opens the page in a headless Chromium, listens to its network traffic, iframes included, and keeps the first `.m3u8` it asks for. Each attempt uses a throwaway profile and gives up after 45 seconds.

Many video servers only answer if the request carries the same `Referer` and `User-Agent` the player sent, and a web page can't set those headers itself. So the video goes through `/api/proxy`: the backend requests the playlist with the headers it saw while resolving, and rewrites it so every segment also goes through the proxy.

![Player with the bar of the day's matches on top](docs/watch.jpg)

## Trying it

You need Go, Node and `ungoogled-chromium` in `/usr/bin/ungoogled-chromium` (the path is in `streams.go`).

```sh
cd frontend && npm install && cd ..
make dev
```

The frontend is at `http://localhost:5173` and the backend on port 8080.

It is meant to run on your machine. The proxy fetches whatever https address it is given and there are no users, so don't leave port 8080 open to the internet.

## API

| Method | Path | What it does |
|---|---|---|
| GET | `/api/events/` | Today's matches with their links |
| POST | `/api/resolve/` | Takes `{"url": "..."}` with the player page, returns the stream address |
| GET | `/api/proxy/` | Playlists and segments, with the headers the CDN expects |

Responses are always `{status, data}`, a format that also comes from SafeTwitch.

## What breaks

This depends on other people's pages, so it breaks. Rojadirecta changes domain every so often, and its different versions don't always have the match list. Players also change often, and when that happens the resolver has to be adjusted by hand.

SportLibre doesn't host or store any video. What each link has behind it, and whether you can watch it where you live, is up to you to check.

## To do

- Take the resolving strategies out of the code, so that adapting to a change doesn't mean a new version
- A terminal client, in the style of [livescore-cli](https://github.com/codeezer/livescore-cli)
- Tests for the match list parser

## Built with

Go, Gin, goquery and chromedp in the backend. SvelteKit, Svelte 5, Tailwind 4 and hls.js in the frontend.
