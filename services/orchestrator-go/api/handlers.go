package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	pb "github.com/francescoVarsa/aura/orchestrator/proto"
	"github.com/francescoVarsa/aura/orchestrator/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
)

type Handler struct {
	DB       *pgx.Conn
	engineAI *grpc.ClientConn
}

func NewHandler(db *pgx.Conn, engineConn *grpc.ClientConn) (*Handler, error) {
	return &Handler{
		DB:       db,
		engineAI: engineConn,
	}, nil
}

func (h *Handler) ProcessHandler(c *gin.Context) {
	var json struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. Chiama il server Python per ottenere l'embedding
	ctx := c.Request.Context()

	client := pb.NewDocumentProcessorClient(h.engineAI)

	resp, err := client.GenerateEmbeddings(ctx, &pb.EmbedRequest{Content: json.Content})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Errore AI"})
		return
	}

	// 4. SALVATAGGIO NEL DATABASE
	vectorString := utils.FormatVector(resp.Vectors)
	_, err = h.DB.Exec(ctx,
		"INSERT INTO documents (content, embedding) VALUES ($1, $2)",
		json.Content, vectorString)

	if err != nil {
		log.Printf("Errore salvataggio DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Errore salvataggio database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "Dato salvato permanentemente nel database vettoriale",
		"content": json.Content,
	})

}

func (h *Handler) SearchHandler(c *gin.Context) {
	var json struct {
		Query string `json:"query" binding:"required"`
	}

	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Chiedi al Worker Python il vettore della domanda
	ctx := c.Request.Context()

	client := pb.NewDocumentProcessorClient(h.engineAI)

	resp, err := client.GenerateEmbeddings(ctx, &pb.EmbedRequest{Content: json.Query})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Errore AI Worker"})
		return
	}

	// 2. Formatta il vettore per Postgres
	vectorStr := utils.FormatVector(resp.Vectors)

	// 3. Esegui la query di similarità
	// L'operatore <=> calcola la distanza del coseno. 1 - distanza = similarità.
	rows, err := h.DB.Query(ctx, `
        SELECT content, 1 - (embedding <=> $1::vector) AS score 
        FROM documents 
        ORDER BY score DESC 
        LIMIT 3`, vectorStr)

	if err != nil {
		log.Printf("Errore query DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Errore ricerca"})
		return
	}
	defer rows.Close()

	// 4. Raccogli i risultati
	type SearchResult struct {
		Content string  `json:"content"`
		Score   float64 `json:"score"`
	}
	var results []SearchResult

	for rows.Next() {
		var res SearchResult
		if err := rows.Scan(&res.Content, &res.Score); err != nil {
			continue
		}
		results = append(results, res)
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   json.Query,
		"results": results,
	})
}

func (h *Handler) UploadHandler(c *gin.Context) {
	// 1. Ricevi il file dal form
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File non trovato"})
		return
	}

	f, _ := file.Open()
	defer f.Close()

	// 2. Leggi il contenuto
	content, _ := io.ReadAll(f)
	text := string(content)

	// 3. Dividi in pezzi da 500 caratteri
	chunks := utils.SplitTextSmart(text, 500)

	ctx := c.Request.Context()

	for _, chunk := range chunks {
		// Genera embedding
		client := pb.NewDocumentProcessorClient(h.engineAI)
		resp, err := client.GenerateEmbeddings(ctx, &pb.EmbedRequest{Content: chunk})
		if err != nil {
			continue
		}

		vectorStr := utils.FormatVector(resp.Vectors)

		// Crea una mappa per i metadati
		meta := map[string]interface{}{
			"status":     "ingested",
			"source":     "manual_upload",
			"created_at": time.Now().Format(time.RFC3339),
		}

		// Trasforma la mappa in JSON per Postgres
		metaJSON, _ := json.Marshal(meta)

		// 4. Salva nel DB con nome file
		_, err = h.DB.Exec(ctx,
			"INSERT INTO documents (content, embedding, file_name, metadata) VALUES ($1, $2, $3, $4)",
			chunk, vectorStr, file.Filename, metaJSON)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "chunks": len(chunks)})
}

func (h *Handler) AskHandler(c *gin.Context) {
	start := time.Now()
	var req struct {
		Query string `json:"query"`
	}

	ctx := c.Request.Context()

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload non valido"})
		return
	}

	// --- 1. GENERAZIONE EMBEDDING PER LA QUERY ---
	// Dobbiamo trasformare la domanda dell'utente in un vettore per cercarla nel DB
	client := pb.NewDocumentProcessorClient(h.engineAI)
	embedResp, err := client.GenerateEmbeddings(ctx, &pb.EmbedRequest{
		Content: req.Query,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Errore AI Worker (Embedding)"})
		return
	}

	// Convertiamo il vettore []float32 in stringa per PostgreSQL
	vectorStr := utils.FormatVector(embedResp.Vectors)

	// --- 2. RETRIEVAL: RICERCA NEL DATABASE ---
	// Cerchiamo i 3 chunk più simili usando l'operatore <=> (cosine distance)
	rows, err := h.DB.Query(ctx,
		"SELECT content FROM documents ORDER BY embedding <=> $1 LIMIT 3",
		vectorStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Errore ricerca Database"})
		return
	}
	defer rows.Close()

	var contexts []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err == nil {
			contexts = append(contexts, content)
		}
	}

	if len(contexts) == 0 {
		c.JSON(http.StatusOK, gin.H{"answer": "Non ho trovato informazioni nei miei documenti per rispondere a questa domanda."})
		return
	}

	// --- 3. GENERATION: RISPOSTA FINALE DALL'LLM ---
	// Mandiamo a Python la domanda originale e i pezzi di testo trovati
	clientAI := pb.NewAIClient(h.engineAI)
	stream, err := clientAI.GenerateAnswer(ctx, &pb.AnswerRequest{
		Query:   req.Query,
		Context: contexts,
	})

	// Impostiamo gli header per lo streaming HTTP
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	firstTokenReceived := false

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break // Fine della risposta
		}
		if err != nil {
			c.SSEvent("error", err.Error())
			return
		}

		if !firstTokenReceived {
			ttft := time.Since(start).Milliseconds()
			fmt.Printf("\n⏱️  TIME TO FIRST TOKEN: %v\n", ttft)
			firstTokenReceived = true
		}

		// Spediamo la parola al client
		c.Writer.WriteString("data: " + resp.Answer + "\n\n")
		c.Writer.Flush() // Forza l'invio immediato del pacchetto
	}
}
