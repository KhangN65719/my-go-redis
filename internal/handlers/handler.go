package handlers

import "net/http"

func (c *Cache) Get(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")
	
	c.mu.Lock()
	val, ok := c.Storage[key]
	c.mu.Unlock()

	if !ok{
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(val))
}

func (c *Cache) Set(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")
	val := r.PathValue("value")

	c.mu.Lock()
	c.Storage[key] = val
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
		w.Write([]byte("1"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("1"))
}
