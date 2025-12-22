package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
)

// SetupRouter configura tutte le rotte dell'applicazione
func SetupRouter(db *pgx.Conn, engineConn *grpc.ClientConn) (*gin.Engine, error) {
	r := gin.Default()
	h, err := NewHandler(db, engineConn)

	if err != nil {
		return nil, err
	}

	// Gruppo API per versionamento (buona pratica per il futuro)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/process", h.ProcessHandler) // Ingestione singola stringa
		v1.POST("/search", h.SearchHandler)   // Ricerca semantica
		v1.POST("/upload", h.UploadHandler)   // Caricamento file (che implementeremo)
		v1.POST("/ask", h.AskHandler)         // Q&A con LLM + retrieval
	}

	return r, nil
}
