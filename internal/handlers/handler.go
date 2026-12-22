package handlers

import "net/http"

func (c *Cache) Get(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")
	
	c.mu.RLock()
	val, ok := c.Storage[key]
	c.mu.RUnlock()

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

}
