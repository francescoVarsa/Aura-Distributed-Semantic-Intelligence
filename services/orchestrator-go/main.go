package main

import (
	"context"
	"log"

	// Il driver per Postgres

	"github.com/francescoVarsa/aura/orchestrator/api"
	"github.com/francescoVarsa/aura/orchestrator/client"
	"github.com/francescoVarsa/aura/orchestrator/database"
)

const DB_URL = "postgres://user:password@localhost:5432/aura_db"
const AI_ADDR = "localhost:50051"

func main() {
	// 1. Connessione al database Postgres
	// Nota: "db" è il nome del servizio nel docker-compose se Go girasse in Docker,
	// ma visto che lo lanci da locale usiamo "localhost"

	dbConn, err := database.Connect(context.Background(), DB_URL)

	if err != nil {
		log.Fatalf("Errore connessione DB: %v", err)

	}
	defer dbConn.Close(context.Background())

	log.Println("Connesso al database Postgres!")

	// 2. Connessione al server Python gRPC
	conn, err := client.NewAIClient(AI_ADDR)

	if err != nil {
		log.Fatalf("Impossibile connettersi al worker AI: %v", err)
	}
	defer conn.Close()

	r, err := api.SetupRouter(dbConn, conn)

	log.Println("Orchestratore pronto sulla porta 8080...")
	r.Run(":8080")
}
