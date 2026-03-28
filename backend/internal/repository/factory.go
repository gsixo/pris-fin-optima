package repository

type Factory interface {
	Person() PersonRepository
	Account() AccountRepository
	Category() CategoryRepository
	Transaction() TransactionRepository
	Offer() OfferRepository
}

type factory struct {
	person      PersonRepository
	account     AccountRepository
	category    CategoryRepository
	transaction TransactionRepository
	offer       OfferRepository
}

func NewFactory() Factory {
	return &factory{
		person:      NewPersonRepository(),
		account:     NewAccountRepository(),
		category:    NewCategoryRepository(),
		transaction: NewTransactionRepository(),
		offer:       NewOfferRepository(),
	}
}

func (f *factory) Person() PersonRepository      { return f.person }
func (f *factory) Account() AccountRepository     { return f.account }
func (f *factory) Category() CategoryRepository   { return f.category }
func (f *factory) Transaction() TransactionRepository { return f.transaction }
func (f *factory) Offer() OfferRepository         { return f.offer }
