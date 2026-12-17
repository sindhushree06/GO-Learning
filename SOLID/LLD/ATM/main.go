package main

import (
	"errors"
	"fmt"
	"time"
)

type Card struct {
	CardNumber string
	AccountID  int
	PIN        string
}

type Account struct {
	ID     int
	amount int
}

type Transaction struct {
	amount int
	Type   string
	time   time.Time
}

type ATM struct {
	cards          map[string]*Card
	accounts       map[int]*Account
	CurrentAccount *Account
	CashBalance    int
	transactions   []Transaction
}

func NewATM(cashBalance int) *ATM {
	atm := &ATM{
		cards:       make(map[string]*Card),
		accounts:    make(map[int]*Account),
		CashBalance: cashBalance,
	}
	return atm
}

func (a *ATM) AddAccount(account *Account) {
	a.accounts[account.ID] = account
}

func (a *ATM) AddCard(card *Card) {
	a.cards[card.CardNumber] = card
}

func (a *ATM) Authenticate(cardNumber string, pin string) error {
	card, exists := a.cards[cardNumber]
	if !exists {
		return errors.New("invalid card")
	}

	if card.PIN != pin {
		return errors.New("incorrect pin")
	}

	account, exists := a.accounts[card.AccountID]
	if !exists {
		return errors.New("account does not exists")
	}
	a.CurrentAccount = account
	return nil
}

func (a *ATM) WithDraw(amount int) error {
	if a.CurrentAccount == nil {
		return errors.New("please authenticate first")
	}
	if amount <= 0 {
		return errors.New("invalid amount")
	}

	if a.CashBalance < amount {
		return errors.New("invalid cash balance")
	}

	if amount > a.CurrentAccount.amount {
		return errors.New("insufficient account balance")
	}

	a.CurrentAccount.amount -= amount
	a.CashBalance -= amount
	a.addTransaction("WITHDRAW", amount)
	return nil
}

func (a *ATM) Deposit(amount int) error {
	if a.CurrentAccount == nil {
		return errors.New("please authenticate first")
	}
	if amount <= 0 {
		return errors.New("invalid amount")
	}

	a.CurrentAccount.amount += amount
	a.CashBalance += amount

	a.addTransaction("DEPOSIT", amount)
	return nil
}

func (a *ATM) addTransaction(transactionType string, amount int) {
	transaction := Transaction{
		amount: amount,
		time:   time.Now(),
		Type:   transactionType,
	}
	a.transactions = append(a.transactions, transaction)
}

func (a *ATM) CheckBalance() (int, error) {
	if a.CurrentAccount == nil {
		return 0, errors.New("please authenticate first")
	}

	return a.CurrentAccount.amount, nil
}

func (a *ATM) EjectCard() {
	a.CurrentAccount = nil
	fmt.Println("Please collect your card")
}

func main() {
	atm := NewATM(50000)

	// Create account
	account := &Account{
		ID:     101,
		amount: 10000,
	}

	atm.AddAccount(account)

	// Create card
	card := &Card{
		CardNumber: "123456",
		PIN:        "1234",
		AccountID:  101,
	}

	atm.AddCard(card)

	// Authenticate
	err := atm.Authenticate("123456", "1234")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Authentication successful")

	// Check balance
	balance, _ := atm.CheckBalance()
	fmt.Println("Balance:", balance)

	// Withdraw
	err = atm.WithDraw(2000)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Withdrawal successful")
	}

	// Deposit
	err = atm.Deposit(3000)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Deposit successful")
	}

	// Updated balance
	balance, _ = atm.CheckBalance()
	fmt.Println("Updated balance:", balance)

	// Eject card
	atm.EjectCard()
}
