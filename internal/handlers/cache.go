package handlers

import "sync"

type Cache struct{
	Storage map[string]string
	mu 		sync.RWMutex
}
