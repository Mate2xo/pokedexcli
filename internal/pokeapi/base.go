package pokeapi

import (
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
