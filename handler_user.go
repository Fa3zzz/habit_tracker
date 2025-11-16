package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Fa3zzz/habit_tracker/internal/database"
)

func (apiCfg *apiConfig) handlerUserRegister(w http.ResponseWriter, r *http.Request) {
	type Paramaters struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Paramaters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("error parsing json:%v", err))
		return
	}

	pass, err := HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("eror setting password:%v", err))
		return
	}

	user, err := apiCfg.DB.RegisterUser(r.Context(), database.RegisterUserParams{
		Username:     params.Username,
		Email:        params.Email,
		PasswordHash: pass,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in user sign up:%v", err))
		return
	}

	respondWithJson(w, 201, user)

}
