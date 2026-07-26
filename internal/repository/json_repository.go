package repository

import (
	"bank-cli/internal/models"
	"encoding/json"
	"errors"
	"os"
)

type JSONRepository struct {
	filePath string
	accounts []models.Account
}

func (r *JSONRepository) load() error {

	data, err := os.ReadFile(r.filePath)

	if err != nil {

		if errors.Is(err, os.ErrNotExist) {

			r.accounts = []models.Account{}

			return nil
		}

		err = json.Unmarshal(data, &r.accounts)
		if err != nil {
			return err
		}

		return err
	}

	return nil
}

func (r *JSONRepository) save() error {
	data, err := json.MarshalIndent(r.accounts, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(r.filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func NewJSONRepository(filePath string) (*JSONRepository, error) {
	repo := &JSONRepository{
		filePath: filePath,
		accounts: []models.Account{},
	}

	if err := repo.load(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *JSONRepository) Create(account models.Account) error {
	r.accounts = append(r.accounts, account)
	return r.save()
}

func (r *JSONRepository) GetAll() ([]models.Account, error) {
	return r.accounts, nil
}
