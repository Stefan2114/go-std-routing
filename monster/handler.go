package monster

import (
	"encoding/json"
	"go-routing/middleware"
	"log"
	"net/http"
	"strconv"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.AuthUserID).(string)

	if !ok {
		log.Println("Invalid user id")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	log.Println("received request to create a monster for user: ", userID)
	w.Write([]byte("Monster created for: " + userID))
}

func (h *Handler) FindByID(w http.ResponseWriter, r *http.Request) {
	log.Println("handling READ request - Method:", r.Method)
	monster, exists := loadMonsters()[r.PathValue("id")]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(monster)
}

func (h *Handler) UpdateByID(w http.ResponseWriter, r *http.Request) {
	log.Println("Handling UPDATE request - Method:", r.Method)
}

func (h *Handler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	log.Println("received DELETE request for monster")
}

func (h *Handler) PatchByID(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) Options(w http.ResponseWriter, r *http.Request) {
}

type Monster struct {
	ID     uint     `json:"id"`
	Name   string   `json:"name"`
	Powers []string `json:"powers"`
}

func monsters() []Monster {
	return []Monster{
		{
			ID:     1,
			Name:   "Dracula",
			Powers: []string{"Immortality", "Shape-shifting", "Mind Control"},
		},
		{
			ID:     2,
			Name:   "Frankenstein",
			Powers: []string{"Superhuman Strength", "Endurance"},
		},
		{
			ID:     3,
			Name:   "Werewolf",
			Powers: []string{"Shape-shifting", "Enhanced Senses", "Regeneration"},
		},
		{
			ID:     4,
			Name:   "Zombie",
			Powers: []string{"Undead Physiology", "Immunity to Pain"},
		},
		{
			ID:     5,
			Name:   "Mummy",
			Powers: []string{"Immortality", "Control over Sand"},
		},
	}
}

func loadMonsters() map[string]Monster {
	monsters := monsters()
	res := make(map[string]Monster, len(monsters))

	for _, x := range monsters {
		res[strconv.Itoa(int(x.ID))] = x
	}

	return res
}
