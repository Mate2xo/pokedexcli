package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Mate2xo/pokedexcli/internal/pokecache"
)

const baseURL string = "https://pokeapi.co/api/v2/"

type Endpoints interface {
	Pokemon(name string) (Pokemon, error)
	LocationArea(url string) (LocationAreaResponse, error)
	LocationAreas(url *string) (LocationAreasResponse, error)
}

type Client struct {
	http  HTTPClient
	cache *pokecache.Cache
}

type HTTPClient interface {
	Get(url string) (*http.Response, error)
}

func NewClient(timeout, cacheExpiration time.Duration) *Client {
	return &Client{
		http: &http.Client{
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

	err = json.Unmarshal(body, &obj)
	if err != nil {
		return fmt.Errorf("while decoding `response.Body` -> %w", err)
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

	if response.StatusCode > 399 {
		return body, HTTPError{status: response.Status, body: body}
	}

	client.cache.Add(string(url), body)

	return body, nil
}

type HTTPError struct {
	status string
	body   []byte
}

func (e HTTPError) Error() string {
	return fmt.Sprintf("response failed with status %s: %s", e.status, string(e.body))
}
