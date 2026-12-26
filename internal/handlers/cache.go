package handlers

import (
	"sync"
	"time"
)

type Entries struct{
	Value 		string
	TimeCreated time.Time
	ExpiresAt 	time.Time
}

type Cache struct{
	Storage 	map[string]Entries
	MaxEntries  int
	mu 			sync.Mutex
}
