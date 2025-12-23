package main

type Store interface {
	populateTable() error
	preateNewUrl() error
	getRedirect() string
}
