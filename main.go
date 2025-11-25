// package main

// import (
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"os"

// 	"github.com/joho/godotenv"
// 	"github.com/twilio/twilio-go"
// 	openapi "github.com/twilio/twilio-go/rest/api/v2010"
// )

// // sendSMSHandler sends an SMS via Twilio
// func sendSMSHandler(w http.ResponseWriter, r *http.Request) {
// 	sid := os.Getenv("TWILIO_ACCOUNT_SID")
// 	token := os.Getenv("TWILIO_AUTH_TOKEN")
// 	if sid == "" || token == "" {
// 		http.Error(w, "Missing TWILIO_ACCOUNT_SID or TWILIO_AUTH_TOKEN", 500)
// 		return
// 	}

// 	client := twilio.NewRestClientWithParams(twilio.ClientParams{
// 		Username: sid,
// 		Password: token,
// 	})

// 	params := &openapi.CreateMessageParams{}
// 	params.SetTo("+918590923292")  // Receiver number
// 	params.SetFrom("+12179099534") // Twilio number
// 	params.SetBody("Hello! Keerthana!!!!")
// 	params.SetStatusCallback("https://00c74fdcac7b.ngrok-free.app/sms-status") // Status callback URL

// 	resp, err := client.Api.CreateMessage(params)
// 	if err != nil {
// 		http.Error(w, err.Error(), 500)
// 		return
// 	}

// 	fmt.Println("✅ SMS Sent! SID:", *resp.Sid)
// 	w.Write([]byte(*resp.Sid))
// }

// // smsStatusHandler handles Twilio delivery status updates
// func smsStatusHandler(w http.ResponseWriter, r *http.Request) {
// 	if err := r.ParseForm(); err != nil {
// 		http.Error(w, "Failed to parse form", http.StatusBadRequest)
// 		return
// 	}

// 	form := make(map[string]string)
// 	for k, v := range r.PostForm {
// 		if len(v) > 0 {
// 			form[k] = v[0]
// 		}
// 	}

// 	b, _ := json.MarshalIndent(form, "", "  ")
// 	fmt.Println("📩 SMS Status Callback:", string(b))

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	w.Write(b)
// }

// // incomingSMSHandler handles messages sent to your Twilio number
// func incomingSMSHandler(w http.ResponseWriter, r *http.Request) {
// 	if err := r.ParseForm(); err != nil {
// 		http.Error(w, "Failed to parse form", 400)
// 		return
// 	}

// 	from := r.FormValue("From")
// 	to := r.FormValue("To")
// 	body := r.FormValue("Body")

// 	fmt.Printf("📩 Incoming SMS from %s to %s: %s\n", from, to, body)

// 	// Optional: handle STOP/START keywords
// 	if body == "STOP" {
// 		fmt.Printf("⚠️ %s opted out\n", from)
// 	} else if body == "START" {
// 		fmt.Printf("✅ %s opted back in\n", from)
// 	}

// 	// Respond to sender (TwiML)
// 	w.Header().Set("Content-Type", "text/xml")
// 	w.WriteHeader(http.StatusOK)
// 	w.Write([]byte(`<Response><Message>Thanks for your message!</Message></Response>`))
// }

// func main() {
// 	// Load .env file
// 	if err := godotenv.Load(".env"); err != nil {
// 		fmt.Println("⚠️  No .env file found — using environment variables")
// 	}

// 	fmt.Println("🚀 Server running at http://localhost:9000")
// 	http.HandleFunc("/send", sendSMSHandler)
// 	http.HandleFunc("/sms-status", smsStatusHandler)
// 	http.HandleFunc("/incoming-sms", incomingSMSHandler) // Handle inbound SMS

// 	// Start server
// 	if err := http.ListenAndServe(":9000", nil); err != nil {
// 		fmt.Println("❌ Server error:", err.Error())
// 	}
// }
package main

import (
    "github.com/gin-gonic/gin"
    "twilio/database"
    "twilio/handlers"
)

func main() {
    database.Connect()      // connect DB
    r := gin.Default()      // create server
    r.POST("/store", handlers.StoreValue)
    r.Run(":8080")          // start server
}
