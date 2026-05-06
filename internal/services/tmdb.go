package services

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Movie struct {
	Title string `json:"title"`
}

type TMDBResponse struct {
	Results []Movie `json:"results"`
}

func GetTrending(apiKey string) ([]Movie, error) {
	url := fmt.Sprintf(
		"https://api.themoviedb.org/3/trending/movie/day?api_key=%s",
		apiKey,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data TMDBResponse
	json.NewDecoder(resp.Body).Decode(&data)

	return data.Results, nil
}
