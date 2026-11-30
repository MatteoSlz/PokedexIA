
document.addEventListener("DOMContentLoaded", () => {

    const searchInput = document.getElementById("searchPokemon");
    const cards = [...document.querySelectorAll(".pokemon-card")];
    const filterButtons = document.querySelectorAll(".filter-button");
    const countElement = document.getElementById("pokemonCount");
    const noResults = document.getElementById("noResults");
    const randomButton = document.getElementById("randomPokemon");

    const STORAGE_KEY = "pokedex-favorites";

    let favorites = [];

    try {
        favorites = JSON.parse(localStorage.getItem(STORAGE_KEY)) || [];
    } catch {
        favorites = [];
    }

    let currentFilter = "all";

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

        if (!button) return;

        const isFavorite = favorites.includes(id);

        button.classList.toggle("is-favorite", isFavorite);
        button.textContent = isFavorite ? "★" : "☆";

        button.setAttribute(
            "aria-label",
            isFavorite ? "Retirer des favoris" : "Ajouter aux favoris"
        );
    });
}

    function filterCards() {

        const search = searchInput
            ? searchInput.value.toLowerCase().trim()
            : "";

        let visibleCount = 0;

        cards.forEach(card => {

            const name = card.dataset.name.toLowerCase();
            const id = card.dataset.id;

            const matchesSearch =
                name.includes(search) || id.includes(search);

            const matchesFilter =
                currentFilter === "all" ||
                favorites.includes(id);

            const visible = matchesSearch && matchesFilter;

            card.hidden = !visible;

            if (visible) visibleCount++;

        });

        if (countElement) {
            countElement.textContent = visibleCount;
        }

        if (noResults) {
            noResults.hidden = visibleCount !== 0;
        }
    }

    cards.forEach(card => {

        const button = card.querySelector(".favorite-button");

        button.addEventListener("click", event => {

            event.preventDefault();
            event.stopPropagation();

            const id = card.dataset.id;

            if (favorites.includes(id)) {
                favorites = favorites.filter(item => item !== id);
            } else {
                favorites.push(id);
            }

            saveFavorites();
            updateFavoriteButtons();
            filterCards();

        });

    });

    if (searchInput) {
        searchInput.addEventListener("input", filterCards);
    }

    filterButtons.forEach(button => {

        button.addEventListener("click", () => {

            filterButtons.forEach(item =>
                item.classList.remove("active")
            );

            button.classList.add("active");
            currentFilter = button.dataset.filter;

            filterCards();

        });

    });

    if (randomButton) {

        randomButton.addEventListener("click", () => {

            const availableCards = cards.filter(card =>
                !card.hidden
            );

            if (availableCards.length === 0) return;

            const randomIndex = Math.floor(
                Math.random() * availableCards.length
            );

            const selected = availableCards[randomIndex];

            window.location.href =
                "/pokemon/" + selected.dataset.id;

        });

    }

    updateFavoriteButtons();
    filterCards();

});


document.addEventListener("DOMContentLoaded", () => {

    const bars = document.querySelectorAll(".stat-fill");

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

        bar.style.width = "0%";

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

});

