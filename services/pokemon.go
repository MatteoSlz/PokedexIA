package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"pokedex/api"
	"pokedex/models"
)

const maxResponseSize = 5 * 1024 * 1024

func fetchJSON(client *http.Client, endpoint string, target any) error {
	if client == nil {
		return fmt.Errorf("%w: client HTTP absent", models.ErrRequestSend)
	}

	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return fmt.Errorf("%w: %v", models.ErrRequestCreation, err)
	}

	request.Header.Set("User-Agent", "Pokedex-App/2.0")
	request.Header.Set("Accept", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %v", models.ErrRequestSend, err)
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return models.ErrNotFound
	default:
		return fmt.Errorf(
			"%w (status HTTP %d)",
			models.ErrUnexpectedState,
			response.StatusCode,
		)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return fmt.Errorf("%w: %v", models.ErrDecode, err)
	}

	if len(body) > maxResponseSize {
		return fmt.Errorf("%w: réponse trop volumineuse", models.ErrDecode)
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("%w: %v", models.ErrDecode, err)
	}

	return nil
}

func GetCharacter(client *http.Client, id string) (*models.Character, error) {
	idNumber, err := strconv.Atoi(id)
	if err != nil || idNumber < 1 || idNumber > 1025 {
		return nil, models.ErrInvalidID
	}

	endpoint := strings.TrimRight(api.BaseURL, "/") + "/" +
		strconv.Itoa(idNumber)

	var character models.Character

	if err := fetchJSON(client, endpoint, &character); err != nil {
		return nil, err
	}

	if character.ID != idNumber {
		return nil, fmt.Errorf("%w: identifiant incohérent", models.ErrDecode)
	}

	return &character, nil
}

func GetList(client *http.Client) (*models.List, error) {
	baseURL, err := url.Parse(strings.TrimRight(api.BaseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", models.ErrRequestCreation, err)
	}

	query := baseURL.Query()
	query.Set("limit", "1025")
	query.Set("offset", "0")
	baseURL.RawQuery = query.Encode()

	var list models.List

	if err := fetchJSON(client, baseURL.String(), &list); err != nil {
		return nil, err
	}

	return &list, nil
}
