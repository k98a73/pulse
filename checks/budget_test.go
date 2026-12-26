package checks

import (
	"testing"
	"time"
)

func TestBudgetExhaustedOnlyOnceTheBudgetHasPassed(t *testing.T) {
	// Given: a sweep that started just now, and one that started a full budget ago.
	fresh := time.Now()
	spent := time.Now().Add(-dueChecksBudget)

	// When: the budget is checked.
	// Then: a fresh sweep may start monitors, and a spent one may not.
	if budgetExhausted(fresh, dueChecksBudget) {
		t.Error("expected a fresh sweep to still have budget")
	}
	if !budgetExhausted(spent, dueChecksBudget) {
		t.Error("expected a sweep that used its whole budget to stop starting monitors")
	}
}
