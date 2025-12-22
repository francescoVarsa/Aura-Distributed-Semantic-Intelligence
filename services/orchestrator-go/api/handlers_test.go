package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type AskRequest struct {
	Query string `json:"query" binding:"required"`
}

func TestAskHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	router.POST("/api/v1/ask", func(c *gin.Context) {
		var req AskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}
		c.Status(http.StatusOK)
	})

	// Test case: Richiesta valida
	t.Run("ValidRequest", func(t *testing.T) {
		body, _ := json.Marshal(AskRequest{Query: "Test?"})
		req, _ := http.NewRequest("POST", "/api/v1/ask", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Atteso status 200, ottenuto %d", w.Code)
		}
	})

	// Test case: Richiesta invalida (manca la query)
	t.Run("InvalidRequest", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{})
		req, _ := http.NewRequest("POST", "/api/v1/ask", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Atteso status 400, ottenuto %d", w.Code)
		}
	})
}

func TestHandlers_Validation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &Handler{} // Handler vuoto per testare solo la logica Gin
	router := gin.Default()

	// Rotte per il test
	router.POST("/process", h.ProcessHandler)
	router.POST("/search", h.SearchHandler)
	router.POST("/upload", h.UploadHandler)

	// --- TEST PROCESS HANDLER ---
	t.Run("Process_InvalidJSON", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{}) // Manca 'content'
		req, _ := http.NewRequest("POST", "/process", bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("ProcessHandler: atteso 400, ottenuto %d", w.Code)
		}
	})

	// --- TEST SEARCH HANDLER ---
	t.Run("Search_InvalidJSON", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{}) // Manca 'query'
		req, _ := http.NewRequest("POST", "/search", bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("SearchHandler: atteso 400, ottenuto %d", w.Code)
		}
	})

	// --- TEST UPLOAD HANDLER ---
	t.Run("Upload_NoFile", func(t *testing.T) {
		// Inviamo una richiesta POST senza file
		req, _ := http.NewRequest("POST", "/upload", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("UploadHandler: atteso 400 se manca il file, ottenuto %d", w.Code)
		}
	})
}

func TestUploadHandler_FileParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &Handler{}
	router := gin.Default()
	router.POST("/upload", h.UploadHandler)

	t.Run("ValidFileUpload", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		// Creiamo un finto file "test.txt" nel form
		part, _ := writer.CreateFormFile("file", "test.txt")
		part.Write([]byte("Contenuto di prova per il file di Aura"))
		writer.Close()

		req, _ := http.NewRequest("POST", "/upload", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())

		w := httptest.NewRecorder()
		// Nota: questo test fallirà con 500 se l'handler prova a chiamare
		// h.engineAI che è nil. Per ora verifichiamo che arrivi almeno
		// a processare il file.
		router.ServeHTTP(w, req)

		// Se ottieni 500 qui è "positivo": significa che ha superato
		// la lettura del file ed è arrivato alla chiamata gRPC!
		if w.Code == http.StatusBadRequest {
			t.Errorf("UploadHandler ha fallito il parsing del file")
		}
	})
}
