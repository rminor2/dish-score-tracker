# 🏀 Dr. Dish Score Tracker

A full-stack score-tracking system for **Dr. Dish** basketball shooting machines:
register players, record every shot, and serve a **live leaderboard** ranked by
points and shooting percentage.

> Originally built during a Full-Stack Developer internship at **Why Not Go Pro**.
> Refactored here into a clean, tested **Go + PostgreSQL** service with a live
> browser dashboard.

**▶ Live demo:** https://rminor2.github.io/dish-score-tracker/

---

## What it does

- **Players** register for a training session.
- Each **shot** is recorded as a make (3 points) or a miss (0) — the same scoring
  the gym uses on the floor.
- A **live leaderboard** ranks shooters by total points, then by makes, and shows
  each player's shooting percentage in real time.

The hosted demo is a self-contained browser dashboard that **simulates** a live
session across six machines so anyone can see the system in motion without a
backend. The production logic lives in the Go API below.

## Architecture

```
dish-score-tracker/
├── web/                 # Live demo dashboard (static HTML/CSS/JS — deployed to GitHub Pages)
│   ├── index.html
│   ├── styles.css
│   └── app.js           # live session simulation + leaderboard
└── server/              # Go JSON API (the production backend)
    ├── main.go          # HTTP server + routes
    ├── game.go          # domain model: Player, takeShot (3 pts/make)
    ├── store.go         # Store interface + in-memory implementation
    ├── game_test.go     # unit tests
    └── schema.sql       # PostgreSQL schema + leaderboard view
```

The server is written against a small `Store` interface. It ships with a
thread-safe **in-memory** store so it runs with zero dependencies, and the same
interface is backed by **PostgreSQL** in production (`server/schema.sql`).

## Run the API locally

```bash
cd server
go run .
# listening on :8080  (set PORT to override)
```

### Endpoints

| Method | Path                     | Description                              |
|--------|--------------------------|------------------------------------------|
| `GET`  | `/health`                | Liveness check                           |
| `POST` | `/players`               | Add a player — body `{"name":"..."}`     |
| `POST` | `/players/{id}/shots`    | Record a shot — `{"made":true}` or `{"skill":0.6}` |
| `GET`  | `/leaderboard`           | Players ranked by points, then makes     |

```bash
curl -X POST localhost:8080/players -d '{"name":"Marcus T."}'
curl -X POST localhost:8080/players/1/shots -d '{"made":true}'
curl localhost:8080/leaderboard
```

## Run the tests

```bash
cd server
go test ./...
```

## Tech

- **Go** (standard library `net/http`, no framework) — JSON API + tests
- **PostgreSQL** — production datastore (`schema.sql`, with a `leaderboard` view)
- **Vanilla HTML/CSS/JS** — the live demo dashboard (no build step)

## Author

**Ryan Minor** — [github.com/rminor2](https://github.com/rminor2)
Licensed under the MIT License.
