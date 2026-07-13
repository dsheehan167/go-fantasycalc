package fantasycalc

import (
	"context"
	"testing"
)

func TestValueTrends_Get(t *testing.T) {
	tt := []struct {
		testcase   string
		request    TrendRequest
		shouldPass bool
	}{
		{
			"default request (1QB redraft, 30 days)",
			TrendRequest{},
			true,
		},
		{
			"dynasty superflex two weeks",
			TrendRequest{IsDynasty: true, NumQBs: 2, LastXDays: 14},
			true,
		},
		{
			"single day window",
			TrendRequest{LastXDays: 1},
			true,
		},
		{
			"invalid NumQBs",
			TrendRequest{NumQBs: 3},
			false,
		},
		{
			"invalid LastXDays",
			TrendRequest{LastXDays: -7},
			false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			trends, err := testClient.GetValueTrends(context.Background(), tc.request)
			if err != nil {
				if tc.shouldPass {
					t.Errorf("unexpected error: %v", err)
					return
				}
				t.Logf("expected error: %v", err)
				return
			}

			if !tc.shouldPass {
				t.Errorf("expected failure but got %d trends", len(trends))
				return
			}

			// Risers first is part of the contract callers lean on.
			for i := 1; i < len(trends); i++ {
				if trends[i].Change > trends[i-1].Change {
					t.Errorf("trends not sorted descending at index %d", i)
					return
				}
			}

			t.Logf("retrieved %d trends, top riser %s (%+d)", len(trends), trends[0].Player.Name, trends[0].Change)
		})
	}
}
