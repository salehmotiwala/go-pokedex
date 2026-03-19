package pokeapi

import "encoding/json"

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + name

	res, err := c.httpClient.Get(url)

	if err != nil {
		return Pokemon{}, err
	}

	defer res.Body.Close()

	pokemon := Pokemon{}
	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&pokemon); err != nil {
		return pokemon, err
	}

	return pokemon, nil
}
