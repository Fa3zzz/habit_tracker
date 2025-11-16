package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Fa3zzz/habit_tracker/internal/database"
	"github.com/go-chi/chi/v5"
)

func (apiCfg *apiConfig) handlerAddHabit(w http.ResponseWriter, r *http.Request, user database.User) {
	type Paramerters struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Paramerters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error parsing json:%v", err))
		return
	}

	uname := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}
	desc := sql.NullString{
		String: params.Description,
		Valid:  true,
	}

	habit, err := apiCfg.DB.CreateHabit(r.Context(), database.CreateHabitParams{
		UserID:      uname,
		Name:        params.Name,
		Description: desc,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't add habit:%v", err))
		return
	}

	respondWithJson(w, 201, habit)

}

func (apiCfg *apiConfig) handlerHabitCheckin(w http.ResponseWriter, r *http.Request, user database.User) {

	habitID, err := strconv.Atoi(chi.URLParam(r, "habitid"))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("no habit ID provided in the url:%v", err))
		return
	}

	habit, err := apiCfg.DB.GetHabitByID(r.Context(), int32(habitID))
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("habit not found:%v", err))
		return
	}

	if habit.LastCheckinDate.Valid {
		today := time.Now().Truncate(24 * time.Hour)
		last := habit.LastCheckinDate.Time.Truncate(24 * time.Hour)

		if last.Equal(today) {
			respondWithError(w, 400, "already checked in for the day")
			return
		}
	}

	habit, err = apiCfg.DB.IncresseHabitStreak(r.Context(), int32(habitID))
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("habit does not exist:%v", err))
		return
	}
	respondWithJson(w, 200, habit)

}

func (apiCfg *apiConfig) handlerGetAllHabits(w http.ResponseWriter, r *http.Request, user database.User) {

	uID := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	habits, err := apiCfg.DB.GetHabitsByUserID(r.Context(), uID)
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("no habits found:%v", err))
		return
	}
	respondWithJson(w, 200, habits)

}

func (apiCfg *apiConfig) handlerDeleteHabit(w http.ResponseWriter, r *http.Request, user database.User) {
	habitID, err := strconv.Atoi(chi.URLParam(r, "habitid"))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid habit id:%v", err))
		return
	}

	habit, err := apiCfg.DB.GetHabitByID(r.Context(), int32(habitID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("habit does not exits:%v", err))
		return
	}

	_, err = apiCfg.DB.DeleteHabitByID(r.Context(), habit.ID)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("couldnt delete habit:%v", err))
		return
	}

	type respMessage struct {
		Msg string
	}

	respondWithJson(w, 204, respMessage{
		Msg: "Habit successully deleted.",
	})

}
