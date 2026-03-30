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