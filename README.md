# go-fantasycalc

A Go client library for the [FantasyCalc](https://fantasycalc.com) fantasy football trade values API.

## Features

- Current market values for any league format (dynasty or redraft, 1QB or superflex, league size, PPR)
- Values derived from real trades across FantasyCalc's connected leagues
- Draft pick values included in dynasty formats
- Cross-platform player ids (Sleeper, MFL, ESPN, Fleaflicker, FFPC) for direct roster joins

## Installation

```bash
go get github.com/dsheehan167/go-fantasycalc
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	fantasycalc "github.com/dsheehan167/go-fantasycalc"
)

func main() {
	ctx := context.Background()

	client, err := fantasycalc.NewClient(ctx, fantasycalc.Config{})
	if err != nil {
		panic(err)
	}

	values, err := client.GetCurrentValues(ctx, fantasycalc.ValuesRequest{
		IsDynasty: true,
		NumQBs:    1,
		NumTeams:  12,
		PPR:       1,
		TEP:       fantasycalc.TEPremiumPlus, // omit for no TE premium
	})
	if err != nil {
		panic(err)
	}

	for _, v := range values[:10] {
		fmt.Printf("%d. %s (%s) = %d\n", v.OverallRank, v.Player.Name, v.Player.Position, v.Value)
	}
}
```

Draft picks appear in dynasty rankings with `Position == fantasycalc.PositionPick` and synthetic Sleeper ids: `FP_<season>_<round>` for generic future picks (`FP_2026_1` is a 2026 1st) and `DP_<round-1>_<slot-1>` for the current year's specific slots (`DP_0_0` is pick 1.01).

## ADP

There is no separate ADP endpoint. Set `IncludeAdp: true` on the values request and read `PlayerValue.MaybeAdp`; it is nil for players without recent draft data, and redraft ADP fills in as draft season approaches.

For mock-draft ADP from Fantasy Football Calculator (a separate provider), see [go-fantasyfootballcalculator](https://github.com/dsheehan167/go-fantasyfootballcalculator).

## Configuration

```go
client, err := fantasycalc.NewClient(ctx, fantasycalc.Config{
	Timeout: 10 * time.Second,
})
```

FantasyCalc values refresh daily; cache responses rather than polling.

## License

MIT
