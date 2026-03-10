package main

import "math/rand"

type Account struct {
	Id        int    `json:"id"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Number    int64  `json:"number"`
	Balance   int64  `json:"balance"`
}

func NewAccount(firstname, lastname string) *Account {
	return &Account{
		Id:        rand.Intn(10000),
		Firstname: firstname,
		Lastname:  lastname,
		Number:    int64(rand.Intn(10000)),
	}
}
