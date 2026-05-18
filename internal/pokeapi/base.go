package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Mate2xo/pokedexcli/internal/pokecache"
)

type Client struct {
	http  http.Client
	cache *pokecache.Cache
}

const baseURL string = "https://pokeapi.co/api/v2/"

func NewClient(timeout, cacheExpiration time.Duration) Client {
	return Client{
		http: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheExpiration),
	}
}

func (client *Client) getResource(url string, obj any) error {
	body, err := client.fetchOrGetBody(url)
	if err != nil {
		return err
	}

	if string(body) == "Not Found" {
		return errors.New("resource not found")
	}

	err = json.Unmarshal(body, &obj)
	if err != nil {
		return fmt.Errorf("while decoding `response.Body` -> %v", err)
	}
	return nil
}

func (client *Client) fetchOrGetBody(url string) ([]byte, error) {
	cached, found := client.cache.Get(url)
	if found {
		return cached, nil
	} else {
		return client.getBody(url)
	}
}

func (client *Client) getBody(url string) ([]byte, error) {
	response, err := client.http.Get(url)
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	client.cache.Add(string(url), body)

	return body, nil
}
