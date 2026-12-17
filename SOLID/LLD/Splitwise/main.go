package main

import (
	"errors"
	"sync"
)

type User struct {
	ID   string
	Name string
}

type Group struct {
	ID      string
	Name    string
	members map[string]*User
}

type Split struct {
	UserID string
	Amount int64
}

type Expense struct {
	ID          string
	Description string
	PaidBy      string
	Amount      int64
	GroupID     string
	splits      []Split
}

func NewGroup(id, name string) *Group {
	return &Group{
		ID:      id,
		Name:    name,
		members: make(map[string]*User),
	}
}

func (g *Group) AddMember(user *User) {
	g.members[user.ID] = user
}

type SplitStrategy interface {
	Calculate(amount int64, userIDs []string) ([]Split, error)
}

type EqualSplitStrategy struct{}

func (e *EqualSplitStrategy) Calculate(amount int64, userIDs []string) ([]Split, error) {
	if amount < 0 || len(userIDs) == 0 {
		return nil, errors.New("invalid split")
	}

	amountForEach := amount / int64(len(userIDs))
	splits := []Split{}

	for _, id := range userIDs {
		splits = append(splits, Split{
			UserID: id,
			Amount: amountForEach,
		})
	}
	return splits, nil
}

type BalanceSheet struct {
	mu sync.Mutex

	Balances map[string]map[string]int64
}

func NewBalanceSheet() *BalanceSheet {
	return &BalanceSheet{
		Balances: make(map[string]map[string]int64),
	}
}

func (b *BalanceSheet) AddExpense(expense *Expense) error {
	//validation

	var total int64
	for _, split := range expense.splits {
		total = split.Amount
	}

	if total != expense.Amount {
		return errors.New("invalid split")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, split := range expense.splits {
		if split.UserID == expense.PaidBy {
			continue
		}
		if b.Balances[split.UserID] == nil {
			b.Balances[split.UserID] = make(map[string]int64)
		}
		if b.Balances[expense.PaidBy] == nil {
			b.Balances[expense.PaidBy] = make(map[string]int64)
		}
		b.Balances[expense.PaidBy][split.UserID] += split.Amount
		b.Balances[split.UserID][expense.PaidBy] -= split.Amount

	}

	return nil

}

//showbalances method

func AddExpense(paidBy string, amount int64, userIDs []string) error {

}
