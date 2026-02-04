// Package handler provides HTTP handlers for the webhook server.
package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/line/line-bot-sdk-go/v8/linebot/webhook"
	"github.com/sakran/project-webhook/internal/line"
)

// WebhookHandler handles LINE webhook events.
type WebhookHandler struct {
	client *line.Client
}

// NewWebhookHandler creates a new webhook handler.
func NewWebhookHandler(client *line.Client) *WebhookHandler {
	return &WebhookHandler{
		client: client,
	}
}

// HandleWebhook processes incoming LINE webhook requests.
func (h *WebhookHandler) HandleWebhook(c *fiber.Ctx) error {
	body := c.Body()

	// Log raw request body
	log.Printf("========== LINE WEBHOOK REQUEST ==========")
	log.Printf("Raw Body: %s", string(body))
	log.Printf("==========================================")

	// Validate signature
	signature := c.Get("X-Line-Signature")
	if !h.validateSignature(body, signature) {
		log.Printf("Invalid signature")
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}

	// Parse webhook request
	var cb webhook.CallbackRequest
	if err := json.Unmarshal(body, &cb); err != nil {
		log.Printf("Error parsing webhook request: %v", err)
		return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
	}

	// Log parsed events
	log.Printf("Destination: %s", cb.Destination)
	log.Printf("Number of events: %d", len(cb.Events))

	// Process events
	for i, event := range cb.Events {
		log.Printf("--- Event #%d ---", i+1)
		if err := h.handleEvent(c.Context(), event); err != nil {
			log.Printf("Error handling event: %v", err)
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

// validateSignature validates the X-Line-Signature header.
func (h *WebhookHandler) validateSignature(body []byte, signature string) bool {
	decoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false
	}

	hash := hmac.New(sha256.New, []byte(h.client.Secret))
	hash.Write(body)
	expected := hash.Sum(nil)

	return hmac.Equal(decoded, expected)
}

// handleEvent processes a single webhook event.
func (h *WebhookHandler) handleEvent(ctx interface{}, event webhook.EventInterface) error {
	log.Printf("Event Type: %T", event)

	switch e := event.(type) {
	case webhook.MessageEvent:
		log.Printf("Timestamp: %d", e.Timestamp)
		log.Printf("ReplyToken: %s", e.ReplyToken)
		h.logSource(e.Source)
		return h.handleMessageEvent(ctx, e)
	case webhook.FollowEvent:
		log.Printf("Follow Event - User followed the bot")
		log.Printf("Timestamp: %d", e.Timestamp)
		h.logSource(e.Source)
		return h.handleFollowEvent(ctx, e)
	case webhook.UnfollowEvent:
		log.Printf("Unfollow Event - User unfollowed the bot")
		h.logSource(e.Source)
		return nil
	case webhook.PostbackEvent:
		log.Printf("Postback Event")
		log.Printf("Postback Data: %s", e.Postback.Data)
		h.logSource(e.Source)
		return h.handlePostbackEvent(ctx, e)
	default:
		log.Printf("Unhandled event type: %T", event)
		return nil
	}
}

// logSource logs the source of the event.
func (h *WebhookHandler) logSource(source webhook.SourceInterface) {
	switch s := source.(type) {
	case webhook.UserSource:
		log.Printf("Source: User (UserID: %s)", s.UserId)
	case webhook.GroupSource:
		log.Printf("Source: Group (GroupID: %s, UserID: %s)", s.GroupId, s.UserId)
	case webhook.RoomSource:
		log.Printf("Source: Room (RoomID: %s, UserID: %s)", s.RoomId, s.UserId)
	default:
		log.Printf("Source: Unknown type %T", source)
	}
}

// handleMessageEvent handles incoming message events.
func (h *WebhookHandler) handleMessageEvent(ctx interface{}, event webhook.MessageEvent) error {
	replyToken := event.ReplyToken

	log.Printf("Message Type: %T", event.Message)

	switch message := event.Message.(type) {
	case webhook.TextMessageContent:
		log.Printf("=== TEXT MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("Text: %s", message.Text)
		return h.handleTextMessage(ctx, replyToken, message)
	case webhook.ImageMessageContent:
		log.Printf("=== IMAGE MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("Content Provider Type: %s", message.ContentProvider.Type)
		return h.replyText(ctx, replyToken, "ได้รับรูปภาพแล้วครับ 📷")
	case webhook.StickerMessageContent:
		log.Printf("=== STICKER MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("Package ID: %s", message.PackageId)
		log.Printf("Sticker ID: %s", message.StickerId)
		return h.replyText(ctx, replyToken, "ได้รับสติกเกอร์แล้วครับ 🎉")
	case webhook.LocationMessageContent:
		log.Printf("=== LOCATION MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("Title: %s", message.Title)
		log.Printf("Address: %s", message.Address)
		log.Printf("Latitude: %f", message.Latitude)
		log.Printf("Longitude: %f", message.Longitude)
		return h.replyText(ctx, replyToken, fmt.Sprintf("ได้รับตำแหน่งที่ตั้งแล้วครับ: %s 📍", message.Address))
	case webhook.AudioMessageContent:
		log.Printf("=== AUDIO MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("Duration: %d ms", message.Duration)
		return h.replyText(ctx, replyToken, "ได้รับไฟล์เสียงแล้วครับ 🎵")
	case webhook.VideoMessageContent:
		log.Printf("=== VIDEO MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("Duration: %d ms", message.Duration)
		return h.replyText(ctx, replyToken, "ได้รับวิดีโอแล้วครับ 🎬")
	case webhook.FileMessageContent:
		log.Printf("=== FILE MESSAGE ===")
		log.Printf("Message ID: %s", message.Id)
		log.Printf("File Name: %s", message.FileName)
		log.Printf("File Size: %d bytes", message.FileSize)
		return h.replyText(ctx, replyToken, fmt.Sprintf("ได้รับไฟล์แล้วครับ: %s 📁", message.FileName))
	default:
		log.Printf("=== UNKNOWN MESSAGE TYPE ===")
		log.Printf("Type: %T", message)
		return nil
	}
}

// handleTextMessage handles text messages with food-related responses.
func (h *WebhookHandler) handleTextMessage(ctx interface{}, replyToken string, message webhook.TextMessageContent) error {
	text := message.Text
	log.Printf("Received text message: %s", text)

	// Simple food-related keyword matching
	response := h.getFoodResponse(text)
	return h.replyText(ctx, replyToken, response)
}

// getFoodResponse returns a response based on food-related keywords.
func (h *WebhookHandler) getFoodResponse(text string) string {
	// Default response
	response := fmt.Sprintf("สวัสดีครับ! คุณพิมพ์ว่า: %s\n\nพิมพ์ 'เมนู' เพื่อดูรายการอาหาร 🍽️", text)

	// Food-related keywords
	foodKeywords := map[string]string{
		"เมนู":     "📋 เมนูอาหารวันนี้:\n1. ข้าวผัด 🍳\n2. ผัดไทย 🍜\n3. ต้มยำกุ้ง 🦐\n4. ส้มตำ 🥗\n5. แกงเขียวหวาน 🍛\n\nพิมพ์ชื่ออาหารเพื่อดูรายละเอียด!",
		"ข้าวผัด":   "🍳 ข้าวผัด\nราคา: 50 บาท\nส่วนประกอบ: ข้าว, ไข่, หอมใหญ่, กระเทียม\nเวลาทำ: 10 นาที",
		"ผัดไทย":   "🍜 ผัดไทย\nราคา: 60 บาท\nส่วนประกอบ: เส้นจันท์, ไข่, เต้าหู้, ถั่วงอก\nเวลาทำ: 15 นาที",
		"ต้มยำ":    "🦐 ต้มยำกุ้ง\nราคา: 120 บาท\nส่วนประกอบ: กุ้ง, เห็ด, ข่า, ตะไคร้, ใบมะกรูด\nเวลาทำ: 20 นาที",
		"ส้มตำ":    "🥗 ส้มตำ\nราคา: 45 บาท\nส่วนประกอบ: มะละกอ, มะเขือเทศ, ถั่วฝักยาว, กุ้งแห้ง\nเวลาทำ: 5 นาที",
		"แกงเขียวหวาน": "🍛 แกงเขียวหวาน\nราคา: 80 บาท\nส่วนประกอบ: ไก่, มะเขือ, ใบโหระพา, กะทิ\nเวลาทำ: 25 นาที",
		"สวัสดี":   "สวัสดีครับ! 👋 ยินดีต้อนรับสู่ Food Bot\n\nพิมพ์ 'เมนู' เพื่อดูรายการอาหาร 🍽️",
		"help":   "📖 วิธีใช้งาน:\n- พิมพ์ 'เมนู' เพื่อดูรายการอาหาร\n- พิมพ์ชื่ออาหารเพื่อดูรายละเอียด\n- ส่งรูปภาพอาหารเพื่อรับคำแนะนำ",
	}

	for keyword, resp := range foodKeywords {
		if contains(text, keyword) {
			response = resp
			break
		}
	}

	return response
}

// contains checks if text contains keyword (simple implementation).
func contains(text, keyword string) bool {
	return len(text) >= len(keyword) && (text == keyword ||
		len(text) > len(keyword) && (text[:len(keyword)] == keyword ||
			text[len(text)-len(keyword):] == keyword ||
			findSubstring(text, keyword)))
}

// findSubstring checks if keyword exists in text.
func findSubstring(text, keyword string) bool {
	for i := 0; i <= len(text)-len(keyword); i++ {
		if text[i:i+len(keyword)] == keyword {
			return true
		}
	}
	return false
}

// handleFollowEvent handles follow events.
func (h *WebhookHandler) handleFollowEvent(ctx interface{}, event webhook.FollowEvent) error {
	replyToken := event.ReplyToken
	welcomeMessage := "🎉 ยินดีต้อนรับสู่ Food Bot!\n\nขอบคุณที่เพิ่มเป็นเพื่อนครับ\n\nพิมพ์ 'เมนู' เพื่อดูรายการอาหาร 🍽️\nพิมพ์ 'help' เพื่อดูวิธีใช้งาน 📖"
	return h.replyText(ctx, replyToken, welcomeMessage)
}

// handlePostbackEvent handles postback events.
func (h *WebhookHandler) handlePostbackEvent(ctx interface{}, event webhook.PostbackEvent) error {
	log.Printf("Received postback: %s", event.Postback.Data)
	replyToken := event.ReplyToken
	return h.replyText(ctx, replyToken, fmt.Sprintf("ได้รับ postback: %s", event.Postback.Data))
}

// replyText sends a text reply message.
func (h *WebhookHandler) replyText(ctx interface{}, replyToken, text string) error {
	_, err := h.client.Bot.ReplyMessage(&messaging_api.ReplyMessageRequest{
		ReplyToken: replyToken,
		Messages: []messaging_api.MessageInterface{
			messaging_api.TextMessage{
				Text: text,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to reply message: %w", err)
	}
	return nil
}

// HealthCheck handles health check requests.
func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "project-webhook",
	})
}
