package handlers

import "net/http"

func (c *Cache) Get(w http.ResponseWriter, r *http.Request){
	key := r.PathValue("key")

	val, ok := c.Storage[key]
	if !ok{
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(val))
}

func (c *Cache) Set(w http.ResponseWriter, r *http.Request){

}

func (c *Cache) Delete(w http.ResponseWriter, r *http.Request){

}
