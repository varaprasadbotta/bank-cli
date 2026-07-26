package main

import (
	"bank-cli/internal/models"
	"bank-cli/internal/repository"
	"fmt"
	"time"
)

func main() {

	repo, err := repository.NewJSONRepository("data/accounts.json")

	if err != nil {
		fmt.Println(err)
		return
	}

	account := models.Account{
		ID:        "ACC002",
		Name:      "Harika",
		Balance:   5000,
		CreatedAt: time.Now(),
	}

	err1 := repo.Create(account)

	if err1 != nil {
		fmt.Println(err)
		return
	}

	accounts, err := repo.GetAll()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(accounts)
}
