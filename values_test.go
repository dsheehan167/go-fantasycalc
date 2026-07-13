package fantasycalc

import (
	"context"
	"testing"
)

func TestCurrentValues_Get(t *testing.T) {
	tt := []struct {
		testcase   string
		request    ValuesRequest
		shouldPass bool
	}{
		{
			"default request (1QB redraft)",
			ValuesRequest{},
			true,
		},
		{
			"dynasty",
			ValuesRequest{IsDynasty: true},
			true,
		},
		{
			"superflex dynasty half PPR",
			ValuesRequest{IsDynasty: true, NumQBs: 2, NumTeams: 10, PPR: 0.5},
			true,
		},
		{
			"with adp",
			ValuesRequest{IncludeAdp: true},
			true,
		},
		{
			"TE premium",
			ValuesRequest{IsDynasty: true, TEP: TEPremiumPlusPlus, IncludeRosterPercent: true},
			true,
		},
		{
			"invalid TEP",
			ValuesRequest{TEP: "te+++"},
			false,
		},
		{
			"invalid NumQBs",
			ValuesRequest{NumQBs: 3},
			false,
		},
		{
			"invalid PPR",
			ValuesRequest{PPR: 2},
			false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			values, err := testClient.GetCurrentValues(context.Background(), tc.request)
			if err != nil {
				if tc.shouldPass {
					t.Errorf("unexpected error: %v", err)
					return
				}
				t.Logf("expected error: %v", err)
				return
			}

			if !tc.shouldPass {
				t.Errorf("expected failure but got %d values", len(values))
				return
			}

			if len(values) == 0 {
				t.Error("expected non-empty values")
				return
			}
			top := values[0]
			if top.Player.Name == "" || top.Value <= 0 || top.OverallRank != 1 {
				t.Errorf("top value looks wrong: %+v", top)
			}
			if top.Player.SleeperID == "" {
				t.Errorf("top player missing sleeper id: %+v", top.Player)
			}

			if tc.request.IsDynasty {
				picks := 0
				for _, v := range values {
					if v.Player.IsDraftPick() {
						picks++
					}
				}
				if picks == 0 {
					t.Error("dynasty values contain no draft picks")
				}
			}

			t.Logf("retrieved %d values, top: %s (%d)", len(values), top.Player.Name, top.Value)
		})
	}
}
