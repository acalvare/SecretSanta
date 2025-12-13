package handlers

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"secret-santa/internal/common"
	"secret-santa/internal/db"
	"secret-santa/internal/models"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestGiftUploadWorkflow(t *testing.T) {
	// 1. Setup InMemory DB
	repo := db.NewInMemoryRepository()
	handler := NewEventHandler(repo)

	// 2. Seed Data
	user := &models.User{GoogleID: "gid_123", Name: "Alice", Email: "alice@example.com"}
	repo.CreateOrUpdateUser(context.Background(), user)
	ownerID := user.ID // Capture generated ID
	
	event, _ := repo.CreateEvent(context.Background(), ownerID, "Holiday Party")
	
	// Simulate event being in MATCHED state so uploads are allowed
	repo.UpdateEventStatus(context.Background(), event.ID, models.StatusMatched)

	// Minimal Valid PNG Header
	validImgBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

	// 3. Helper to make request
	makeUploadRequest := func(title, comment string, fileBytes []byte) *httptest.ResponseRecorder {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		
		if title != "" {
			writer.WriteField("title", title)
		}
		if comment != "" {
			writer.WriteField("comment", comment)
		}
		
		// Add file
		if fileBytes != nil {
			part, _ := writer.CreateFormFile("image", "gift.png")
			part.Write(fileBytes)
		}
		
		writer.Close()

		req := httptest.NewRequest("POST", fmt.Sprintf("/api/events/%s/gift", event.ID), body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		
		// Inject User Auth Context
		ctx := context.WithValue(req.Context(), common.UserIDKey, ownerID)
		
		// Inject Chi URL Param
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", event.ID)
		ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)

		rr := httptest.NewRecorder()
		handler.UploadGift(rr, req.WithContext(ctx))
		return rr
	}

	// 4. Test Case: First Upload (Success)
	t.Run("First Upload", func(t *testing.T) {
		rr := makeUploadRequest("Super Cool Gadget", "Enjoy!", validImgBytes)
		
		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		// Verify DB State
		members, _ := repo.GetMembers(context.Background(), event.ID)
		var me models.Membership
		for _, m := range members {
			if m.UserID == ownerID {
				me = m
				break
			}
		}

		if me.GiftTitle == nil || *me.GiftTitle != "Super Cool Gadget" {
			t.Errorf("Expected title 'Super Cool Gadget', got %v", me.GiftTitle)
		}
		if me.GiftComment == nil || *me.GiftComment != "Enjoy!" {
			t.Errorf("Expected comment 'Enjoy!', got %v", me.GiftComment)
		}
		if me.GiftImageURL == nil || *me.GiftImageURL == "" {
			t.Error("Expected image URL to be set")
		}
	})

	// 5. Test Case: Edit/Update (Success Overwrite)
	t.Run("Update Gift", func(t *testing.T) {
		rr := makeUploadRequest("Better Gadget", "Actually, I changed my mind.", validImgBytes)
		
		if rr.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", rr.Code)
		}

		// Verify DB State Updated
		members, _ := repo.GetMembers(context.Background(), event.ID)
		var me models.Membership
		for _, m := range members {
			if m.UserID == ownerID {
				me = m
				break
			}
		}

		// Should be NEW values
		if me.GiftTitle == nil || *me.GiftTitle != "Better Gadget" {
			t.Errorf("Expected updated title 'Better Gadget', got %v", me.GiftTitle)
		}
		if me.GiftComment == nil || *me.GiftComment != "Actually, I changed my mind." {
			t.Errorf("Expected updated comment, got %v", me.GiftComment)
		}
	})

	// 6. Test Case: Malicious File (Security Check)
	t.Run("Malicious File", func(t *testing.T) {
		// Exploitative content but masquerading with .jpg extension
		// Content is plain text/PHP, so magic number check should fail
		maliciousBytes := []byte("<?php system('rm -rf /'); ?>")
		
		// Create request manually to control filename extension vs content
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("image", "exploit.php.jpg") // Extension suggests valid
		part.Write(maliciousBytes)                                  // Content is invalid
		writer.Close()

		req := httptest.NewRequest("POST", fmt.Sprintf("/api/events/%s/gift", event.ID), body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		
		// Context
		ctx := context.WithValue(req.Context(), common.UserIDKey, ownerID)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", event.ID)
		ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)

		rr := httptest.NewRecorder()
		handler.UploadGift(rr, req.WithContext(ctx))

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected 400 Bad Request for malicious file, got %d", rr.Code)
		}
		
		// Ideally verify error message?
		// "Invalid image: file type text/plain; charset=utf-8 not allowed"
	})

	// 7. Test Case: Non-Member Upload (DoS Security Check)
	t.Run("Non-Member Upload", func(t *testing.T) {
		// New Stranger User
		stranger := &models.User{GoogleID: "gid_999", Name: "Stranger", Email: "stranger@danger.com"}
		repo.CreateOrUpdateUser(context.Background(), stranger)
		
		// 32MB buffer is too big for memory, but let's try a small file
		rr := httptest.NewRecorder()
		
		// Manual Request Construction for stranger
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("image", "spam.png")
		part.Write(validImgBytes)
		writer.Close()

		req := httptest.NewRequest("POST", fmt.Sprintf("/api/events/%s/gift", event.ID), body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		
		ctx := context.WithValue(req.Context(), common.UserIDKey, stranger.ID)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", event.ID)
		ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)

		handler.UploadGift(rr, req.WithContext(ctx))

		if rr.Code != http.StatusForbidden {
			t.Errorf("Expected 403 Forbidden for non-member, got %d", rr.Code)
		}
	})
}
