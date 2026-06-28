package services

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/BeeCodingAI/triana-api/config"
	"github.com/BeeCodingAI/triana-api/models"
	"github.com/BeeCodingAI/triana-api/schemas"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetLLMResponse(newMessage string, session *models.Session) (string, error) {
	// Dummy JSON response mocking the AI behavior
	dummyResponse := `{
		"next_action": "CONTINUE_CHAT",
		"reply": "Ini adalah respons AI dummy. Apa keluhan yang Anda rasakan hari ini?",
		"doctor_id": "",
		"prediagnosis": ""
	}`

	// Optional: Alternate responses based on conversation length
	if len(session.Messages) >= 4 {
		dummyResponse = `{
			"next_action": "APPOINTMENT",
			"reply": "Berdasarkan gejala Anda, saya sarankan Anda untuk berkonsultasi dengan dokter umum. Nomor antrean telah dikirimkan.",
			"doctor_id": "00000000-0000-0000-0000-000000000000",
			"prediagnosis": "Gejala umum"
		}`
	}

	return dummyResponse, nil
}

func UpdateChatHistory(sessionId string, newMessage string, LLMResponse string) error {

	// get the session from the database
	var session models.Session
	err := config.DB.Where("id = ?", sessionId).First(&session).Error
	if err != nil {
		return fmt.Errorf("error fetching session: %v", err)
	}

	// append the new message and LLM response to the chat history
	now := time.Now()
	newUserMessage := models.Message{Role: "user", Content: newMessage, SessionID: session.ID, CreatedAt: now, UpdatedAt: now}
	newLLMResponse := models.Message{Role: "triana", Content: LLMResponse, SessionID: session.ID, CreatedAt: now.Add(time.Millisecond), UpdatedAt: now.Add(time.Millisecond)}

	// save the new messages to the database
	if err := config.DB.Create(&newUserMessage).Error; err != nil {
		return fmt.Errorf("error saving user message: %v", err)
	}

	if err := config.DB.Create(&newLLMResponse).Error; err != nil {
		return fmt.Errorf("error saving LLM response: %v", err)
	}

	return nil
}

func GetSessionData(sessionId string) (models.Session, error) {
	// check if session_id exists in the database
	var session models.Session

	err := config.DB.
		Preload("User").
		Preload("Messages", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC") // Order messages by created_at in descending order (for latest messages first)
		}).
		Where("id = ?", sessionId).First(&session).Error

	if err != nil {
		return models.Session{}, fmt.Errorf("session not found: %w", err)
	}

	return session, nil
}

func GetHistory(session *models.Session) []models.Session {
	var history []models.Session
	err := config.DB.Where("user_id = ?", session.User.ID).Where("id != ?", session.ID).Order("created_at DESC").Find(&history).Error
	if err != nil {
		log.Printf("Error fetching session history: %v\n", err)
		return []models.Session{} // Return an empty slice if there's an error
	}

	return history
}

func DoctorDiagnose(sessionId string, diagnosis string) error {
	// Fetch the session from the database
	var session models.Session
	err := config.DB.Where("id = ?", sessionId).First(&session).Error
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	// Update the session with the doctor's diagnosis
	session.DoctorDiagnosis = diagnosis
	session.UpdatedAt = time.Now()

	if err := config.DB.Save(&session).Error; err != nil {
		return fmt.Errorf("failed to save diagnosis: %w", err)
	}

	return nil
}

// RemoveMarkdownAndExtractJSON removes Markdown syntax and extracts the JSON content
func ParseJSON(input string) (schemas.LLMResponse, error) {

	// Extract JSON content
	var responseJSON schemas.LLMResponse
	err := json.Unmarshal([]byte(input), &responseJSON)
	if err != nil {
		return schemas.LLMResponse{}, fmt.Errorf("failed to extract JSON: %w", err)
	}

	return responseJSON, nil
}

func GetSessionsByUserID(userID uuid.UUID) []models.Session {
	var sessions []models.Session
	err := config.DB.Where("user_id = ?", userID).Find(&sessions).Error
	if err != nil {
		return nil
	}
	return sessions
}
