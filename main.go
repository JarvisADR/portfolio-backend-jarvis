package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors" // Impor CORS
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"    // Impor godotenv
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Message struct {
	Name    string    `json:"name" bson:"name" binding:"required"`
	Email   string    `json:"email" bson:"email" binding:"required,email"`
	Message string    `json:"message" bson:"message" binding:"required"`
	SentAt  time.Time `json:"sentAt" bson:"sentAt"`
}

var messageCollection *mongo.Collection

func connectDB(uri string) {
	clientOptions := options.Client().ApplyURI(uri)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Gagal koneksi ke MongoDB: ", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Gagal ping MongoDB: ", err)
	}

	log.Println("Sukses terhubung ke MongoDB!")
	messageCollection = client.Database("portfolioDB").Collection("messages")
}

func saveMessageToDB(msg Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := messageCollection.InsertOne(ctx, msg)
	if err != nil {
		log.Printf("Gagal menyimpan pesan ke DB: %v\n", err)
		return
	}

	log.Printf("Sukses menyimpan pesan dari: %s\n", msg.Name)
}

func handleContactSubmission(c *gin.Context) {
	var msg Message

	if err := c.ShouldBindJSON(&msg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	msg.SentAt = time.Now()

	go saveMessageToDB(msg)

	c.JSON(http.StatusAccepted, gin.H{"message": "Pesan Anda telah diterima dan sedang diproses"})
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file, pastikan file .env ada")
	}

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("MONGO_URI harus diatur di file .env")
	}

	connectDB(mongoURI)

	r := gin.Default()

	config := cors.DefaultConfig()
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
    	frontendURL = "http://localhost:5173"
	}
	config.AllowOrigins = []string{frontendURL}
	config.AllowMethods = []string{"POST", "OPTIONS"}
	r.Use(cors.New(config))

	api := r.Group("/api/v1")
	{
		api.POST("/contact", handleContactSubmission)
	}

	port := os.Getenv("PORT")
	if port == "" {
    	port = "8080"
	}
	log.Println("Server is running on	 port:", port)
	r.Run(":" + port)
}