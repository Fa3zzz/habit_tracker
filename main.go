package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Fa3zzz/habit_tracker/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {

	godotenv.Load(".env")

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("Couldn't find DB_URL..")
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Fatal("Couldn't find PORT")
	}

	conn, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Println("Connection refused:", err)
	}
	apiCfg := apiConfig{
		DB: database.New(conn),
	}
	err = conn.Ping()
	if err != nil {
		log.Fatalf("Connection unsuccessful:%v", err)
	} else {
		log.Println("Connection successful...")
	}

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://*", "https://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"LINK"},
		AllowCredentials: true,
		MaxAge:           3000,
	}))
	habRouter := chi.NewRouter()
	habRouter.Get("/healthz", handlerHealthz)
	habRouter.Post("/user/register", apiCfg.handlerUserRegister)
	habRouter.Post("/habits", apiCfg.middlewareAuth(apiCfg.handlerAddHabit))
	habRouter.Post("/habits/{habitid}", apiCfg.middlewareAuth(apiCfg.handlerHabitCheckin))
	habRouter.Get("/habits", apiCfg.middlewareAuth(apiCfg.handlerGetAllHabits))
	habRouter.Delete("/habits/{habitid}", apiCfg.middlewareAuth(apiCfg.handlerDeleteHabit))

	router.Mount("/hab", habRouter)

	srvr := &http.Server{
		Handler: router,
		Addr:    ":" + portStr,
	}
	log.Printf("Server starting on port:%v", portStr)
	err = srvr.ListenAndServe()
	if err != nil {
		log.Fatalf("Error starting server:%v", portStr)
	}
}
