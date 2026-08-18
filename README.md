# CSMix.Matchmaking

Forms the matches: parties, queues, and getting ten people to say yes.

## What this service does

Everything up to the moment ten players have accepted, and nothing after it.

- **Parties and invitations** — who queues together, and who leads.
- **Queues** — joining, leaving, and how long someone has been waiting.
- **Criteria** — region and rating, and how far both are allowed to stretch as a
  wait gets long.
- **Team formation** — turning ten candidates into two fives.
- **The proposal** — offering the match, collecting the accepts.
- **Timeouts and penalties** — what happens to the player who let the window
  lapse, and to the nine who did not.
- **Publishing `MatchReadyToCreate`** — the one thing the rest of the platform
  waits on.

It does not know what a round is, what a map veto is, or what a server is. The
moment the tenth accept lands, this service is done.

## Storage

| | |
|---|---|
| **Redis** | queues, presence, the accept timers — state measured in seconds |
| **PostgreSQL** | queue configuration, and the history worth keeping |

The split is the interesting part: a queue is not a table. Ten thousand players
waiting is ten thousand writes a second that nobody will ever read again, and
Postgres is the wrong tool for something whose whole life is ninety seconds.

## Events

| | |
|---|---|
| out | `MatchReadyToCreate` |

## What CSMix is

A competitive Counter-Strike platform in the shape of GamersClub or FACEIT:
players sign in with Steam, queue alone or as a party, get matched into two
teams of five, veto maps, play on a server the platform provisions for them, and
come out the other side with a rating that moved.

It is split into services on purpose, and each one owns its own storage:

| Service | Owns |
|---|---|
| [CSMix.Accounts](https://github.com/tiago-bitten/CSMix.Accounts) | identity, Steam sign-in, tokens, bans — .NET |
| [CSMix.BFF](https://github.com/tiago-bitten/CSMix.BFF) | the only service a browser talks to |
| [CSMix.Matchmaking](https://github.com/tiago-bitten/CSMix.Matchmaking) | parties, queues, forming a match, getting it accepted |
| [CSMix.Matches](https://github.com/tiago-bitten/CSMix.Matches) | the match itself, from accepted to finished |
| [CSMix.GameServers](https://github.com/tiago-bitten/CSMix.GameServers) | the machines and the server processes on them |
| [CSMix.Rating](https://github.com/tiago-bitten/CSMix.Rating) | rating, seasons, leaderboards |

The flow they form:

```
Matchmaking  ──MatchReadyToCreate──▶  Matches  ──asks──▶  GameServers
                                         │
                                         └──MatchFinished──▶  Rating
```

## How every CSMix service is put together

- **`internal/<slice>/`** — a feature is a folder, not a layer. Inside one, the
  four folders appear as they earn it: `api` (routes and handlers), `app` (the
  use cases), `domain` (the rules), `infra` (the adapters).
- **`internal/shared/`** — config, logging and the inbound edge. Duplicated
  across services rather than shared as a library: `internal/` could not export
  it anyway, and a common module would couple four deploys together.
- **No `pkg/`, no framework.** `net/http` has had method and path routing since
  Go 1.22, which is all any of these need.
- **`X-Api-Key` on every service-to-service call**, and a bearer token from
  Accounts when a call is on a player behalf. Accounts is the only issuer;
  everyone else verifies with the public key from its JWKS.

## Status

**Skeleton.** What exists is the layout, configuration that fails loudly, a
health endpoint and graceful shutdown. There is no business logic yet, and the
dependencies listed above are not wired — `go.mod` has none.

```bash
cp .env.example .env
make run
```

```bash
make test && make lint
```
