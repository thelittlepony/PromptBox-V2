package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var RealTlpApiKey = "YourApiKeyHere"

const (
	TypeRepoInfo      = "ru.tlpteam.PromptBox.V2.Type.RepoInfo"
	TypePrompts       = "ru.tlpteam.PromptBox.V2.Type.Prompts"
	TypePrompt        = "ru.tlpteam.PromptBox.V2.Type.Prompt"
	TypeMsgCreated    = "ru.tlpteam.PromptBox.V2.Type.Message.Created"
	TypeMsgDeleted    = "ru.tlpteam.PromptBox.V2.Type.Message.Deleted"
	TypeErrorGeneric  = "ru.tlpteam.PromptBox.V2.Type.Error.Generic"
	TypeErrorFormat   = "ru.tlpteam.PromptBox.V2.Type.Error.InvalidFormat"
	TypeErrorNotFound = "ru.tlpteam.PromptBox.V2.Type.Error.NotFound"
	TypeErrorAuth     = "ru.tlpteam.PromptBox.V2.Type.Error.Unauthorized"
)

type PromptModel struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type LocalizedContent struct {
	Name             string        `json:"name"`
	ShortDescription string        `json:"short_description"`
	LongDescription  string        `json:"long_description"`
	Prompts          []PromptModel `json:"prompts"`
}

type FullPromptDB struct {
	ID               string `gorm:"primaryKey"`
	Author           string
	TagsJSON         string `json:"-"`
	NSFW             bool
	Creepy           bool
	LocalizationJSON string `json:"-"`
}

type FullPrompt struct {
	Type         string                          `json:"type"`
	ID           string                          `json:"id"`
	Author       string                          `json:"author"`
	Tags         []string                        `json:"tags"`
	NSFW         bool                            `json:"nsfw"`
	Creepy       bool                            `json:"creepy"`
	Localization map[string]LocalizedContent      `json:"localization"`
}

type PromptSummary struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Tags   []string `json:"tags"`
	NSFW   bool     `json:"nsfw"`
	Creepy bool     `json:"creepy"`
	Author string   `json:"author"`
}

type PromptsResponse struct {
	Type    string          `json:"type"`
	Prompts []PromptSummary `json:"prompts"`
}

var db *gorm.DB

func GenerateID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "000000000000000000000000"
	}
	return hex.EncodeToString(b)
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("TlpApiKey")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"type":  TypeErrorAuth,
				"message": "Unauthorized: TlpApiKey header required",
			})
			c.Abort()
			return
		}
		if apiKey != RealTlpApiKey {
			c.JSON(http.StatusUnauthorized, gin.H{
				"type":  TypeErrorAuth,
				"message": "Unauthorized: Invalid key",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func (f *FullPromptDB) ToAPI() FullPrompt {
	var tags []string
	var loc map[string]LocalizedContent
	_ = json.Unmarshal([]byte(f.TagsJSON), &tags)
	_ = json.Unmarshal([]byte(f.LocalizationJSON), &loc)

	return FullPrompt{
		Type:         TypePrompt,
		ID:           f.ID,
		Author:       f.Author,
		Tags:         tags,
		NSFW:         f.NSFW,
		Creepy:       f.Creepy,
		Localization: loc,
	}
}

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("promptbox.db"), &gorm.Config{})
	if err != nil {
		panic("Database connection failed!")
	}

	_ = db.AutoMigrate(&FullPromptDB{})

	r := gin.Default()

	r.GET("/api/v2/repoinfo", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"type":        TypeRepoInfo,
			"name":        "My PromptBox server",
			"description": "PromptBox server",
			"version":     "2.0.0",
		})
	})

	r.GET("/api/v2/prompts", func(c *gin.Context) {
		var dbPrompts []FullPromptDB
		db.Find(&dbPrompts)

		summaries := make([]PromptSummary, 0)
		for _, p := range dbPrompts {
			api := p.ToAPI()
			name := "Unnamed"
			if val, ok := api.Localization["ru"]; ok {
				name = val.Name
			} else if len(api.Localization) > 0 {
				for _, v := range api.Localization {
					name = v.Name
					break
				}
			}

			summaries = append(summaries, PromptSummary{
				ID:     p.ID,
				Name:   name,
				Tags:   api.Tags,
				NSFW:   p.NSFW,
				Creepy: p.Creepy,
				Author: p.Author,
			})
		}
		c.JSON(http.StatusOK, PromptsResponse{
			Type:    TypePrompts,
			Prompts: summaries,
		})
	})

	r.GET("/api/v2/prompts/:id", func(c *gin.Context) {
		id := c.Param("id")
		var p FullPromptDB
		if err := db.First(&p, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"type":  TypeErrorNotFound,
				"message": "Prompt not found",
			})
			return
		}
		c.JSON(http.StatusOK, p.ToAPI())
	})

	private := r.Group("/api/v2")
	private.Use(AuthMiddleware())
	{
		private.POST("/prompts", func(c *gin.Context) {
			var in FullPrompt
			if err := c.ShouldBindJSON(&in); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"type":  TypeErrorFormat,
					"message": err.Error(),
				})
				return
			}

			tj, _ := json.Marshal(in.Tags)
			lj, _ := json.Marshal(in.Localization)

			entry := FullPromptDB{
				ID:               GenerateID(),
				Author:           in.Author,
				TagsJSON:         string(tj),
				NSFW:             in.NSFW,
				Creepy:           in.Creepy,
				LocalizationJSON: string(lj),
			}

			if err := db.Create(&entry).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"type":  TypeErrorGeneric,
					"error": "Database write error",
				})
				return
			}
			c.JSON(http.StatusCreated, gin.H{
				"type":   TypeMsgCreated,
				"id":     entry.ID,
				"message": "Created",
			})
		})

		private.DELETE("/prompts/:id", func(c *gin.Context) {
			id := c.Param("id")
			result := db.Delete(&FullPromptDB{}, "id = ?", id)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"type":  TypeErrorGeneric,
					"message": "Failed to delete",
				})
				return
			}
			if result.RowsAffected == 0 {
				c.JSON(http.StatusNotFound, gin.H{
					"type":  TypeErrorNotFound,
					"message": "Nothing to delete",
				})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"type":   TypeMsgDeleted,
				"status": "Deleted",
			})
		})
	}

	fmt.Println("started")
	r.Run(":6007")
}