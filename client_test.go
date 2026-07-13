package fantasycalc

import (
	"context"
	"testing"
)

func TestClientNew(t *testing.T) {
	tt := []struct {
		testcase   string
		config     Config
		shouldPass bool
	}{
		{
			"default config",
			Config{},
			true,
		},
		{
			"custom config",
			Config{
				Timeout: 10,
			},
			true,
		},
		{
			"invalid timeout",
			Config{
				Timeout: -1,
			},
			false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.testcase, func(t *testing.T) {
			client, err := NewClient(context.Background(), tc.config)
			if err != nil {
				if tc.shouldPass {
					t.Errorf("unexpected error: %v", err)
					return
				}
				t.Logf("expected error: %v", err)
				return
			}

			if !tc.shouldPass {
				t.Errorf("expected failure but got client: %v", client)
				return
			}

			if client == nil {
				t.Errorf("expected non-nil client")
				return
			}
		})
	}
}
