package handlers

import (
	"net/http"
	"strconv"
	"time"
)

func (c *Cache) Get(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")
	
	c.mu.Lock()
	entry, ok := c.Storage[key]

	if !ok{
		c.mu.Unlock()
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if time.Now().After(entry.ExpiresAt){
		delete(c.Storage, key)
		c.mu.Unlock()

		w.WriteHeader(http.StatusNotFound)
		return
	}

	c.mu.Unlock()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(entry.Value))
}

func (c *Cache) Set(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")
	val := r.PathValue("value")
	ttl := r.PathValue("TTL")

	ttlInt, err := strconv.Atoi(ttl)
	if err != nil{
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().Add(time.Duration(ttlInt) * time.Second)

	entry := Entries{
		Value: val,
		TimeCreated: time.Now(),
		ExpiresAt: expiresAt,
	}

	c.mu.Lock()
	c.Storage[key] = entry
	c.mu.Unlock()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (c *Cache) Delete(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")

	c.mu.Lock()
	_, ok := c.Storage[key];
	if ok{
		delete(c.Storage, key)
	}
	c.mu.Unlock()

	if !ok{
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("0"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("1"))
}
