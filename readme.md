
# ⚡ Pokédex Go

Un Pokédex interactif développé en **Go**, utilisant l'API publique [PokéAPI](https://pokeapi.co/).

L'application permet de découvrir les Pokémon, consulter leurs caractéristiques, effectuer des recherches et gérer une liste de favoris.

---

## 📸 Présentation

Pokédex Go est une application web qui propose :

- Une liste de Pokémon avec leurs images.
- Une barre de recherche.
- Un système de favoris.
- Un filtre pour afficher les Pokémon favoris.
- Une sélection aléatoire de Pokémon.
- Une page détaillée pour chaque Pokémon.
- L'affichage des types et des statistiques.

---

## 🚀 Technologies utilisées

| Technologie | Utilisation |
|---|---|
| Go | Backend et serveur HTTP |
| HTML5 | Structure des pages |
| CSS3 | Design et mise en page |
| JavaScript | Interactions dynamiques |
| PokéAPI | Données des Pokémon |
| LocalStorage | Sauvegarde des favoris |

---

## 📁 Structure du projet

```text
PokedexIA/
│
├── main.go
├── go.mod
├── README.md
│
├── api/
│   └── api.go
│
├── models/
│   ├── models.go
│   └── errors.go
│
├── services/
│   ├── pokemon.go
│   └── pokemon_test.go
│
├── routes/
│   └── routes.go
│
├── templates/
│   ├── index.html
│   └── detail.html
│
└── assets/
    ├── css/
    │   └── style.css
    │
    └── js/
        └── app.js
```

---

## ⚙️ Installation

### 1. Cloner le projet

```bash
git clone URL_DU_DEPOT
```

Remplace `URL_DU_DEPOT` par l'adresse de ton dépôt Git.

### 2. Accéder au dossier

```bash
cd PokedexIA
```

### 3. Installer les dépendances

```bash
go mod tidy
```

### 4. Lancer l'application

```bash
go run .
```

### 5. Ouvrir le Pokédex

Dans ton navigateur :

```text
http://localhost:8080
```

---

## 🧪 Tests

Le projet contient des tests automatisés pour vérifier le fonctionnement des services et la gestion des erreurs.

Lancer tous les tests :

```bash
go test ./...
```

Afficher les détails des tests :

```bash
go test ./... -v -count=1
```

Vérifier le code :

```bash
go vet ./...
```

Compiler le projet :

```bash
go build ./...
```

### Tests disponibles

- Validation des identifiants Pokémon.
- Gestion d'un client HTTP absent.
- Gestion d'une URL incorrecte.
- Gestion des erreurs HTTP 404, 500 et 503.
- Détection d'un JSON invalide.
- Détection d'une réponse trop volumineuse.
- Vérification d'une réponse JSON valide.

---

## 🌐 Routes disponibles

| Route | Description |
|---|---|
| `/` | Page d'accueil et liste des Pokémon |
| `/pokemon/25` | Exemple : fiche détaillée de Pikachu |
| `/assets/` | Accès aux fichiers CSS et JavaScript |

---

## ⭐ Fonctionnalités

### Recherche
Rechercher un Pokémon par son nom.

### Favoris
Ajouter ou retirer des Pokémon de ses favoris. Les favoris sont sauvegardés dans le navigateur grâce à LocalStorage.

### Filtrage
Afficher tous les Pokémon ou uniquement les favoris.

### Pokémon aléatoire
Afficher une fiche Pokémon sélectionnée aléatoirement parmi les cartes visibles.

### Fiche détaillée
Consulter les informations d'un Pokémon :
- Identifiant
- Nom
- Image
- Types
- Statistiques

---

## 🔌 API utilisée

Les données proviennent de PokéAPI :

https://pokeapi.co/api/v2/pokemon

Documentation officielle :

https://pokeapi.co/docs/v2

---

## 🔒 Sécurité et gestion des erreurs

Le projet intègre plusieurs protections :

- Validation des identifiants.
- Limitation de la taille des réponses HTTP.
- Gestion des erreurs réseau.
- Vérification des codes de réponse HTTP.
- En-têtes de sécurité HTTP.
- Limitation du temps d'attente des requêtes HTTP.

---

## 📌 Améliorations possibles

- Ajouter une pagination.
- Ajouter des filtres par type.
- Mettre en place un système de cache.
- Ajouter des tests pour les routes HTTP.
- Ajouter un mode sombre et clair.
- Améliorer l'affichage sur mobile.

---

## 👨‍💻 Auteur

Projet personnel réalisé dans le cadre de l'apprentissage du langage Go et du développement web.

---

## 📜 Licence

Projet éducatif et personnel.

Les données Pokémon sont fournies par PokéAPI.
