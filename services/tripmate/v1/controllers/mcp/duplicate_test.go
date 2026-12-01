package mcp

import (
	"testing"

	"github.com/google/uuid"
	expensedomain "github.com/jblabs/tripmate-be/services/tripmate/v1/domain/expense"
	"github.com/jblabs/tripmate-be/services/tripmate/v1/entities/domain/expense"
	"github.com/shopspring/decimal"
)

// A retry with a corrected payer must be saved, not swallowed as a duplicate of the wrong one.
func TestDuplicateMatchNeedsSamePayersAndOwers(t *testing.T) {
	jonathan, firman := uuid.New(), uuid.New()
	amount := decimal.NewFromInt(95)
	saved := []expense.Payer{{UserID: jonathan, Amount: amount}}
	if !samePayers(saved, []expense.Payer{{UserID: jonathan, Amount: amount}}) {
		t.Fatal("identical payers must match")
	}
	if samePayers(saved, []expense.Payer{{UserID: firman, Amount: amount}}) {
		t.Fatal("a different payer must not match")
	}
	if samePayers(saved, []expense.Payer{{UserID: jonathan, Amount: decimal.NewFromInt(50)}, {UserID: firman, Amount: decimal.NewFromInt(45)}}) {
		t.Fatal("a split payment must not match a single payer")
	}

	splits := []expense.Split{{UserID: jonathan, Amount: amount}, {UserID: firman, Amount: decimal.Zero}}
	if !sameOwed(splits, []uuid.UUID{jonathan}) {
		t.Fatal("zero-amount splits must be ignored")
	}
	if sameOwed(splits, []uuid.UUID{firman}) {
		t.Fatal("a different owner must not match")
	}
}

func TestOwedByUsesWhicheverSplitInputIsSet(t *testing.T) {
	ana, budi := uuid.New(), uuid.New()
	if got := owedBy(expensedomain.CreateInput{Participants: []uuid.UUID{ana, budi}}); len(got) != 2 {
		t.Fatalf("equal = %v", got)
	}
	got := owedBy(expensedomain.CreateInput{Weights: map[uuid.UUID]decimal.Decimal{ana: decimal.NewFromInt(100), budi: decimal.Zero}})
	if len(got) != 1 || got[0] != ana {
		t.Fatalf("weights = %v", got)
	}
}
