package pokeapi

import (
	"net/http"
	"time"
)

type Client struct {
	http http.Client
}

const baseURL string = "https://pokeapi.co/api/v2/"

func NewClient() Client {
	return Client{
		http: http.Client{
			Timeout: 5 * time.Second,
		},
	}
}
