package main

import (
	"fmt"
	"net/http"

	"github.com/Fa3zzz/habit_tracker/internal/auth"
	"github.com/Fa3zzz/habit_tracker/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetApiKey(r.Header)
		if err != nil {
			respondWithError(w, 403, fmt.Sprintf("auth error:%v", err))
			return
		}
		user, err := apiCfg.DB.GetUserByApiKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("user doesn't not exist:%v", err))
			return
		}
		handler(w, r, user)
	}
}
