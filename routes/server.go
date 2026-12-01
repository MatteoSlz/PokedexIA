package routes

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pokedex/models"
	"pokedex/services"
)

const maxPokemonID = 1025

func Routeur() error {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	indexTemplate, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return err
	}

	detailTemplate, err := template.ParseFiles("templates/detail.html")
	if err != nil {
		return err
	}

	mux := http.NewServeMux()

	mux.Handle(
		"/assets/",
		http.StripPrefix(
			"/assets/",
			http.FileServer(http.Dir("assets")),
		),
	)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}

		list, err := services.GetList(client)
		if err != nil {
			log.Printf("Erreur GetList : %v", err)
			http.Error(
				w,
				"Impossible de récupérer les Pokémon pour le moment.",
				http.StatusBadGateway,
			)
			return
		}

		pokemons := make([]models.PokemonItem, 0, len(list.Results))

		for _, pokemon := range list.Results {
			parts := strings.Split(
				strings.TrimRight(pokemon.URL, "/"),
				"/",
			)

			if len(parts) == 0 {
				continue
			}

			id := parts[len(parts)-1]

			idNumber, err := strconv.Atoi(id)
			if err != nil || idNumber < 1 || idNumber > maxPokemonID {
				continue
			}

			pokemons = append(pokemons, models.PokemonItem{
				ID:   strconv.Itoa(idNumber),
				Name: pokemon.Name,
				Image: "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/" +
					strconv.Itoa(idNumber) + ".png",
			})
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		if err := indexTemplate.Execute(w, pokemons); err != nil {
			log.Printf("Erreur rendu index : %v", err)
		}
	})

	mux.HandleFunc("/pokemon/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}

		id := strings.TrimPrefix(r.URL.Path, "/pokemon/")

		if id == "" || strings.Contains(id, "/") {
			http.NotFound(w, r)
			return
		}

		idNumber, err := strconv.Atoi(id)
		if err != nil || idNumber < 1 || idNumber > maxPokemonID {
			http.Error(w, "Identifiant Pokémon invalide", http.StatusBadRequest)
			return
		}

		pokemon, err := services.GetCharacter(client, strconv.Itoa(idNumber))
		if err != nil {
			log.Printf("Erreur GetCharacter : %v", err)

			if errors.Is(err, models.ErrNotFound) {
				http.Error(w, "Pokémon introuvable", http.StatusNotFound)
				return
			}

			if errors.Is(err, models.ErrInvalidID) {
				http.Error(w, "Identifiant Pokémon invalide", http.StatusBadRequest)
				return
			}

			http.Error(
				w,
				"Impossible de récupérer cette fiche Pokémon.",
				http.StatusBadGateway,
			)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		if err := detailTemplate.Execute(w, pokemon); err != nil {
			log.Printf("Erreur rendu détail : %v", err)
		}
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Serveur lancé sur http://localhost:8080")

	return server.ListenAndServe()
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		next.ServeHTTP(w, r)
	})
}
