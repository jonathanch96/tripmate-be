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

func TestParseSplitBuildsTheMatchingInput(t *testing.T) {
	ana, budi := uuid.New(), uuid.New()
	names := roster{ana: "Ana", budi: "Budi"}
	equal, err := parseSplit("Equal", []string{ana.String()}, nil, names, "IDR")
	if err != nil || equal.splitType != expense.SplitEqual || len(equal.participants) != 1 || equal.manual != nil {
		t.Fatalf("equal = %+v, %v", equal, err)
	}
	manual, err := parseSplit("manual", nil, []splitInput{{UserID: budi.String(), Value: "95"}}, names, "PHP")
	if err != nil || !manual.manual[budi].Equal(decimal.NewFromInt(95)) || manual.weights != nil {
		t.Fatalf("manual = %+v, %v", manual, err)
	}
	if _, err := parseSplit("item", nil, nil, names, "IDR"); err == nil {
		t.Fatal("item splits must be refused")
	}
	if _, err := parseSplit("equal", nil, nil, names, "IDR"); err == nil {
		t.Fatal("an equal split without participants must be refused")
	}
}
