package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListPokemons(areaName string) (EncountersResp, error) {
	url := baseURL + "/location-area/" + areaName

	if val, ok := c.cache.Get(url); ok {
		encounterResp := EncountersResp{}
		err := json.Unmarshal(val, &encounterResp)
		if err != nil {
			return EncountersResp{}, err
		}
		return encounterResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return EncountersResp{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return EncountersResp{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if resp.StatusCode > 299 {
		return EncountersResp{}, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}
	if err != nil {
		return EncountersResp{}, err
	}
	encounterResp := EncountersResp{}
	err = json.Unmarshal(dat, &encounterResp)
	if err != nil {
		return EncountersResp{}, err
	}

	c.cache.Add(url, dat)
	return encounterResp, nil
}
