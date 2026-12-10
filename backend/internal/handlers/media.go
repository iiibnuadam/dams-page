package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"cv-landing-page-backend/internal/config"

	"github.com/gofiber/fiber/v2"
)

const vercelBlobAPI = "https://blob.vercel-storage.com"

type MediaHandler struct {
	cfg        *config.Config
	httpClient *http.Client
}

func NewMediaHandler(cfg *config.Config) *MediaHandler {
	return &MediaHandler{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (h *MediaHandler) List(c *fiber.Ctx) error {
	if h.cfg.BlobToken == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Blob storage not configured"})
	}

	req, err := http.NewRequest(http.MethodGet, vercelBlobAPI, nil)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create request"})
	}
	req.Header.Set("Authorization", "Bearer "+h.cfg.BlobToken)
	req.Header.Set("x-api-version", "7")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Failed to reach Vercel Blob"})
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read response"})
	}
	if resp.StatusCode >= 400 {
		return c.Status(resp.StatusCode).Send(body)
	}

	var parsed struct {
		Blobs []any `json:"blobs"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Invalid blob response"})
	}
	if parsed.Blobs == nil {
		parsed.Blobs = []any{}
	}

	return c.JSON(parsed.Blobs)
}

func (h *MediaHandler) Upload(c *fiber.Ctx) error {
	if h.cfg.BlobToken == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Blob storage not configured"})
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File is required"})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open file"})
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read file"})
	}

	targetURL := fmt.Sprintf("%s/%s", vercelBlobAPI, url.PathEscape(fileHeader.Filename))
	req, err := http.NewRequest(http.MethodPut, targetURL, bytes.NewReader(data))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create upload request"})
	}
	req.Header.Set("Authorization", "Bearer "+h.cfg.BlobToken)
	req.Header.Set("x-api-version", "7")
	req.Header.Set("x-add-random-suffix", "1")
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Upload failed"})
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read upload response"})
	}
	if resp.StatusCode >= 400 {
		return c.Status(resp.StatusCode).Send(respBody)
	}

	c.Set("Content-Type", "application/json")
	return c.Send(respBody)
}

func (h *MediaHandler) Delete(c *fiber.Ctx) error {
	if h.cfg.BlobToken == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Blob storage not configured"})
	}

	targetURL := c.Query("url")
	if targetURL == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "URL is required"})
	}

	payload, _ := json.Marshal(map[string][]string{
		"urls": {targetURL},
	})

	req, err := http.NewRequest(http.MethodPost, vercelBlobAPI+"/delete", bytes.NewReader(payload))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create delete request"})
	}
	req.Header.Set("Authorization", "Bearer "+h.cfg.BlobToken)
	req.Header.Set("x-api-version", "7")
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Delete failed"})
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return c.Status(resp.StatusCode).Send(body)
	}

	return c.JSON(fiber.Map{"success": true})
}
