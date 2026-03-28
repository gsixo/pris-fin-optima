package handlers

import (
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/gsixo/pris-fin-optima/internal/repository"
	"gorm.io/gorm"
)

type Factory interface {
	Person() *PersonHandler
	Account() *AccountHandler
	Category() *CategoryHandler
	Transaction() *TransactionHandler
	Analytics() *AnalyticsHandler
	Offer() *OfferHandler
}

type factory struct {
	person      *PersonHandler
	account     *AccountHandler
	category    *CategoryHandler
	transaction *TransactionHandler
	analytics   *AnalyticsHandler
	offer       *OfferHandler
}

func NewFactory(db *gorm.DB, repos repository.Factory, llm *anthropic.Client) Factory {
	return &factory{
		person:      NewPersonHandler(db, repos.Person()),
		account:     NewAccountHandler(db, repos.Account()),
		category:    NewCategoryHandler(db, repos.Category()),
		transaction: NewTransactionHandler(db, repos.Transaction()),
		analytics:   NewAnalyticsHandler(db, repos.Transaction()),
		offer:       NewOfferHandler(db, repos.Offer(), repos.Transaction(), repos.Category(), llm),
	}
}

func (f *factory) Person() *PersonHandler      { return f.person }
func (f *factory) Account() *AccountHandler    { return f.account }
func (f *factory) Category() *CategoryHandler  { return f.category }
func (f *factory) Transaction() *TransactionHandler { return f.transaction }
func (f *factory) Analytics() *AnalyticsHandler { return f.analytics }
func (f *factory) Offer() *OfferHandler        { return f.offer }
