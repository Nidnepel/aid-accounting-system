package reference

import "context"

type Headquarters struct {
	ID   int64
	Name string
	Code string
	Kind string
}

type HeadquartersRepository interface {
	ListRegionalHeadquarters(ctx context.Context) ([]Headquarters, error)
}
