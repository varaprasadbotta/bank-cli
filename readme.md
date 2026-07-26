bank-cli/
│
├── cmd/
│ └── main.go
│
├── internal/
│ ├── models/
│ │ ├── account.go
│ │ └── transaction.go
│ │
│ ├── repository/
│ │ ├── account_repository.go
│ │ └── file_repository.go
│ │
│ ├── service/
│ │ ├── account_service.go
│ │ └── transaction_service.go
│ │
│ ├── storage/
│ │ └── json_storage.go
│ │
│ ├── utils/
│ │ ├── id.go
│ │ ├── validation.go
│ │ └── helper.go
│ │
│ └── menu/
│ └── menu.go
│
├── data/
│ ├── accounts.json
│ └── transactions.json
│
├── go.mod
└── README.md
