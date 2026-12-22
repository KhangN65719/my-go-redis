package goredis

import (
	"errors"
	"io"
	"net/http"
)

// Client struct created for the user to
// configure the connection, and the client
type Client struct{
	connectionURL string
	httpClient    *http.Client
}


// Instance of client
func New(URL string) *Client{
	return &Client{
		connectionURL: URL,
		httpClient: &http.Client{},
	}
}


// Grab key from the cache 
func (c *Client) Get(key string)(string, error){
	url := c.connectionURL + "/" + key

	resp, err := c.httpClient.Get(url)
	if err != nil{
		return "", err
	}

	val, err := io.ReadAll(resp.Body)
	if err != nil{
		return "", err
	}

	if resp.StatusCode != 200{
		return resp.Status, errors.New("Nonexistent Key")
	}

	return string(val), nil
}

func (c *Client) Set(key, value string) (string, error){
	return "", nil
}

func (c *Client) Delete(key, value string) (string, error){
	return "", nil
}

