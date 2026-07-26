package repository

import "bank-cli/internal/models"

type AccountRepository interface {
	Create(account models.Account) error
	GetById(id string) (*models.Account, error)
	GetAll() ([]models.Account, error)
	UpdateAccount(account models.Account) error
	Delete(id string) error
}
