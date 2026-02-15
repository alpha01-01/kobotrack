package service

import (
	"errors"
	"testing"
)

func TestIsDuplicateKeyError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "duplicate key", err: errors.New("duplicate key value violates unique constraint"), want: true},
		{name: "unique key", err: errors.New("Violation of UNIQUE KEY constraint 'uq_payments_school_transaction_ref'"), want: true},
		{name: "other", err: errors.New("network timeout"), want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isDuplicateKeyError(tc.err)
			if got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}
