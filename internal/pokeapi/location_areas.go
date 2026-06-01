// Package pokeapi gets and decodes data from the PokeApi.
// Each endpoint is represented through an exported function.
package pokeapi

type LocationAreasResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

type LocationAreaResponse struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (client *Client) LocationAreas(pageURL *string) (LocationAreasResponse, error) {
	endpoint := baseURL + "location-area/"
	if pageURL != nil {
		endpoint = *pageURL
	}

	locationAreasResponse := LocationAreasResponse{}
	err := client.getResource(endpoint, &locationAreasResponse)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	return locationAreasResponse, nil
}

func (client Client) LocationArea(name string) (LocationAreaResponse, error) {
	endpoint := baseURL + "location-area/" + name

	locationAreaResponse := LocationAreaResponse{}
	err := client.getResource(endpoint, &locationAreaResponse)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	return locationAreaResponse, nil
}
