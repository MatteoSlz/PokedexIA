"use strict";

document.addEventListener("DOMContentLoaded", () => {
    initPokemonCollection();
    initPokemonStats();
});

function initPokemonCollection() {
    const searchInput = document.getElementById("searchPokemon");
    const cards = Array.from(document.querySelectorAll(".pokemon-card"));
    const filterButtons = document.querySelectorAll(".filter-button");
    const countElement = document.getElementById("pokemonCount");
    const noResults = document.getElementById("noResults");
    const randomButton = document.getElementById("randomPokemon");

    const STORAGE_KEY = "pokedex-favorites";

    let currentFilter = "all";
    let favorites = loadFavorites();

    function loadFavorites() {
        try {
            const saved = JSON.parse(localStorage.getItem(STORAGE_KEY));

            if (!Array.isArray(saved)) {
                return [];
            }

            return [...new Set(
                saved.filter(
                    id =>
                        typeof id === "string" &&
                        /^[1-9]\d{0,3}$/.test(id) &&
                        Number(id) <= 1025
                )
            )];
        } catch {
            return [];
        }
    }

    function saveFavorites() {
        try {
            localStorage.setItem(
                STORAGE_KEY,
                JSON.stringify(favorites)
            );
        } catch (error) {
            console.warn("Impossible de sauvegarder les favoris :", error);
        }
    }

    function updateFavoriteButtons() {
        cards.forEach(card => {
            const id = card.dataset.id;
            const button = card.querySelector(".favorite-button");

            if (!button) {
                return;
            }

            const isFavorite = favorites.includes(id);

            button.classList.toggle("is-favorite", isFavorite);
            button.textContent = isFavorite ? "★" : "☆";

            button.setAttribute(
                "aria-label",
                isFavorite
                    ? "Retirer des favoris"
                    : "Ajouter aux favoris"
            );

            button.setAttribute(
                "aria-pressed",
                String(isFavorite)
            );
        });
    }

    function filterCards() {
        const search = searchInput
            ? searchInput.value.trim().toLocaleLowerCase("fr")
            : "";

        let visibleCount = 0;

        cards.forEach(card => {
            const name = (card.dataset.name || "").toLocaleLowerCase("fr");
            const id = card.dataset.id || "";

            const matchesSearch =
                name.includes(search) || id.includes(search);

            const matchesFilter =
                currentFilter === "all" ||
                favorites.includes(id);

            const visible = matchesSearch && matchesFilter;

            card.hidden = !visible;

            if (visible) {
                visibleCount++;
            }
        });

        if (countElement) {
            countElement.textContent = String(visibleCount);
        }

        if (noResults) {
            noResults.hidden = visibleCount !== 0;
        }
    }

    cards.forEach(card => {
        const button = card.querySelector(".favorite-button");

        if (!button) {
            return;
        }

        button.addEventListener("click", event => {
            event.preventDefault();
            event.stopPropagation();

            const id = card.dataset.id;

            if (!id) {
                return;
            }

            if (favorites.includes(id)) {
                favorites = favorites.filter(item => item !== id);
            } else {
                favorites.push(id);
            }

            saveFavorites();
            updateFavoriteButtons();
            filterCards();
        });

        const image = card.querySelector(".pokemon-image img");

        if (image) {
            image.addEventListener("error", () => {
                image.hidden = true;
            }, { once: true });
        }
    });

    if (searchInput) {
        searchInput.addEventListener("input", filterCards);
    }

    filterButtons.forEach(button => {
        button.addEventListener("click", () => {
            const filter = button.dataset.filter;

            if (filter !== "all" && filter !== "favorites") {
                return;
            }

            currentFilter = filter;

            filterButtons.forEach(item => {
                const active = item === button;

                item.classList.toggle("active", active);
                item.setAttribute("aria-pressed", String(active));
            });

            filterCards();
        });
    });

    if (randomButton) {
        randomButton.addEventListener("click", () => {
            const availableCards = cards.filter(card => !card.hidden);

            if (availableCards.length === 0) {
                return;
            }

            const randomIndex = Math.floor(
                Math.random() * availableCards.length
            );

            const selected = availableCards[randomIndex];
            const id = selected.dataset.id;

            if (id && /^[1-9]\d{0,3}$/.test(id)) {
                window.location.assign("/pokemon/" + id);
            }
        });
    }

    updateFavoriteButtons();
    filterCards();
}

function initPokemonStats() {
    const bars = document.querySelectorAll(".stat-fill");

    if (bars.length === 0) {
        return;
    }

    const maximumStat = 255;

    bars.forEach((bar, index) => {
        const value = Number(bar.dataset.value);

        if (!Number.isFinite(value) || value < 0) {
            return;
        }

        const percentage = Math.min(
            (value / maximumStat) * 100,
            100
        );

        if (window.matchMedia(
            "(prefers-reduced-motion: reduce)"
        ).matches) {
            bar.style.width = percentage + "%";
            return;
        }

        window.setTimeout(() => {
            bar.style.width = percentage + "%";
        }, 120 + index * 100);
    });
}