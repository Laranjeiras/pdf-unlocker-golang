package main

import (
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

//go:embed index.html
var indexHTML []byte

// ── Decrypt ──────────────────────────────────────────────────────────────────

// decryptPdf decripta proteção nativa PDF (RC4/AES spec) via pdfcpu.
// Suporta PDF 1.4–1.7 com senha de usuário ou owner.
func decryptPdf(data []byte, password string) ([]byte, error) {
	// Arquivo temporário de entrada
	inFile, err := os.CreateTemp("", "pdfdec_in_*.pdf")
	if err != nil {
		return nil, fmt.Errorf("temp in: %w", err)
	}
	defer os.Remove(inFile.Name())
	defer inFile.Close()

	if _, err = inFile.Write(data); err != nil {
		return nil, fmt.Errorf("write temp in: %w", err)
	}
	inFile.Close()

	// Arquivo temporário de saída
	outFile, err := os.CreateTemp("", "pdfdec_out_*.pdf")
	if err != nil {
		return nil, fmt.Errorf("temp out: %w", err)
	}
	outName := outFile.Name()
	outFile.Close()
	defer os.Remove(outName)

	// Configuração: tenta senha de usuário e owner
	conf := model.NewAESConfiguration(password, password, 256)
	conf.Cmd = model.DECRYPT

	if err = api.DecryptFile(inFile.Name(), outName, conf); err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	result, err := os.ReadFile(outName)
	if err != nil {
		return nil, fmt.Errorf("read result: %w", err)
	}

	return result, nil
}

// ── Handler ───────────────────────────────────────────────────────────────────

func uploadHandler(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	password := c.PostForm("password")
	if password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password is required"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer f.Close()

	pdfData, err := io.ReadAll(f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read uploaded file"})
		return
	}

	decrypted, err := decryptPdf(pdfData, password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("decryption failed: %v", err)})
		return
	}

	outputName := "decrypted_" + filepath.Base(fileHeader.Filename)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, outputName))
	c.Data(http.StatusOK, "application/pdf", decrypted)
}

// ── Middleware ────────────────────────────────────────────────────────────────

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := gin.Default()
	r.Use(corsMiddleware())
	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})
	r.POST("/upload", uploadHandler)
	r.Run(":" + port)
}
