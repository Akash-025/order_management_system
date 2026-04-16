package repository

import "context"

type store struct {
	// db connection
}

func NewStore() *store {
	return &store{}
}

func (s *store) Create(context context.Context) error{
	return nil
}

// func (r *store) Create(orderID int32) error {
// 	// insert into DB
// 	return nil
// }