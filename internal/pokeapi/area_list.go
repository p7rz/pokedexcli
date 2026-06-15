package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListAreas(pageURL *string) (LocationAreaResp, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	if val, ok := c.cache.Get(url); ok {
		locationResp := LocationAreaResp{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return LocationAreaResp{}, err
		}
		return locationResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaResp{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaResp{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if resp.StatusCode > 299 {
		return LocationAreaResp{}, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}
	if err != nil {
		return LocationAreaResp{}, err
	}
	locationResp := LocationAreaResp{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return LocationAreaResp{}, err
	}
	c.cache.Add(url, dat)
	return locationResp, nil
}
