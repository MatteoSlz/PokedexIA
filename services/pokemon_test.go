
package services

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pokedex/models"
)

func TestGetCharacterInvalidID(t *testing.T) {
	invalidIDs := []string{
		"",
		"abc",
		"0",
		"-1",
		"1026",
		"99999",
	}

	for _, id := range invalidIDs {
		t.Run("ID_"+id, func(t *testing.T) {
			_, err := GetCharacter(nil, id)

			if !errors.Is(err, models.ErrInvalidID) {
				t.Errorf(
					"Erreur attendue : ErrInvalidID, erreur reçue : %v",
					err,
				)
			}
		})
	}
}

func TestFetchJSONNilClient(t *testing.T) {
	var result map[string]interface{}

	err := fetchJSON(nil, "https://example.com", &result)

	if !errors.Is(err, models.ErrRequestSend) {
		t.Errorf("Erreur attendue : ErrRequestSend, reçu : %v", err)
	}
}

func TestFetchJSONInvalidURL(t *testing.T) {
	client := &http.Client{}
	var result map[string]interface{}

	err := fetchJSON(client, "://url-invalide", &result)

	if !errors.Is(err, models.ErrRequestCreation) {
		t.Errorf("Erreur attendue : ErrRequestCreation, reçu : %v", err)
	}
}

func TestFetchJSONHTTPStatus(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantError  error
	}{
		{
			name:       "Erreur 404",
			statusCode: http.StatusNotFound,
			wantError:  models.ErrNotFound,
		},
		{
			name:       "Erreur 500",
			statusCode: http.StatusInternalServerError,
			wantError:  models.ErrUnexpectedState,
		},
		{
			name:       "Erreur 503",
			statusCode: http.StatusServiceUnavailable,
			wantError:  models.ErrUnexpectedState,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(test.statusCode)
				},
			))
			defer server.Close()

			var result map[string]interface{}

			err := fetchJSON(server.Client(), server.URL, &result)

			if !errors.Is(err, test.wantError) {
				t.Errorf(
					"Erreur attendue : %v, erreur reçue : %v",
					test.wantError,
					err,
				)
			}
		})
	}
}

func TestFetchJSONInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{json incorrect"))
		},
	))
	defer server.Close()

	var result map[string]interface{}

	err := fetchJSON(server.Client(), server.URL, &result)

	if !errors.Is(err, models.ErrDecode) {
		t.Errorf("Erreur attendue : ErrDecode, reçu : %v", err)
	}
}

func TestFetchJSONResponseTooLarge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.Repeat("A", maxResponseSize+1)))
		},
	))
	defer server.Close()

	var result map[string]interface{}

	err := fetchJSON(server.Client(), server.URL, &result)

	if !errors.Is(err, models.ErrDecode) {
		t.Errorf("Erreur attendue : ErrDecode, reçu : %v", err)
	}
}

func TestFetchJSONSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"pikachu"}`))
		},
	))
	defer server.Close()

	var result struct {
		Name string `json:"name"`
	}

	err := fetchJSON(server.Client(), server.URL, &result)

	if err != nil {
		t.Fatalf("Aucune erreur attendue, reçu : %v", err)
	}

	if result.Name != "pikachu" {
		t.Errorf("Nom attendu : pikachu, reçu : %s", result.Name)
	}
}
