package goredis

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// Client struct created for the user to
// configure the connection, and the client
type Client struct{
	connectionURL string
	httpClient    *http.Client
}


// Instance of client
func New(URL string) *Client {
    transport := http.DefaultTransport.(*http.Transport).Clone()

    transport.MaxIdleConns = 100
    transport.MaxIdleConnsPerHost = 100
    transport.MaxConnsPerHost = 100

    return &Client{
        connectionURL: URL,
        httpClient: &http.Client{
            Transport: transport,
        },
    }
}


// Grab key from the cache 
func (c *Client) Get(ctx context.Context, key string)(string, error){
	url := c.connectionURL + "/" + key

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil{
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil{
		return "", err
	}

	defer resp.Body.Close()

	val, err := io.ReadAll(resp.Body)
	if err != nil{
		return "", err
	}

	if resp.StatusCode != 200{
		return resp.Status, fmt.Errorf("Error, status code: %v", resp.StatusCode)
	}

	return string(val), nil
}

func (c *Client) Set(ctx context.Context, key string, value string, ttl int) (string, error){
	ttlStr := strconv.Itoa(ttl)

	url := c.connectionURL + "/" + key + "/" + value + "/" + ttlStr

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil{
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil{
		return "", err
	}

	defer resp.Body.Close()

	code, err := io.ReadAll(resp.Body)
	if err != nil{
		return "", err
	}

	return string(code), nil
}

func (c *Client) Delete(ctx context.Context, key string) (string, error){
	url := c.connectionURL + "/" + key

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil{
		return "", errors.New("Failed to build request")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil{
		return "", errors.New("Failed to send request")
	}

	defer resp.Body.Close()

	succesCode, err := io.ReadAll(resp.Body)
	if err != nil{
		return "", errors.New("Failed to read body")
	}

	return string(succesCode), nil
}

