package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
}

type Task struct {
	ID        int             `json:"id"`
	Title     string          `json:"title"`
	Input     json.RawMessage `json:"input"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

type AgentRun struct {
	ID        int             `json:"id"`
	TaskID    int             `json:"task_id"`
	Result    json.RawMessage `json:"result"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

var db *sql.DB
var jwtSecret string
var agentURL string
var agentHTTPClient = &http.Client{Timeout: 10 * time.Second}

func isDevEnv() bool {
	env := strings.ToLower(strings.TrimSpace(getEnv("APP_ENV", "development")))
	return env == "development" || env == "dev" || env == "local" || env == "test"
}

func loadJWTSecret() string {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" || secret == "please_change_me" || len(secret) < 32 {
		if !isDevEnv() {
			log.Fatal("JWT_SECRET must be set to a strong secret (>= 32 characters) in non-development environments")
		}
		if secret == "" || secret == "please_change_me" {
			buf := make([]byte, 32)
			if _, err := rand.Read(buf); err != nil {
				log.Fatalf("failed to generate ephemeral dev JWT secret: %v", err)
			}
			log.Println("warn: JWT_SECRET not set; using ephemeral random secret for local development")
			return hex.EncodeToString(buf)
		}
	}
	return secret
}

func main() {
	port := getEnv("PORT", "8080")
	jwtSecret = loadJWTSecret()
	agentURL = getEnv("AGENT_URL", "http://agent:8000")

	// Connect to Postgres
	pgUser := getEnv("POSTGRES_USER", "obsy")
	pgPass := os.Getenv("POSTGRES_PASSWORD")
	if pgPass == "" {
		if !isDevEnv() {
			log.Fatal("POSTGRES_PASSWORD must be set in non-development environments")
		}
		pgPass = "obsy"
	}
	pgDB := getEnv("POSTGRES_DB", "obsy")
	pgHost := getEnv("DB_HOST", "postgres")
	sslMode := getEnv("PGSSLMODE", "disable")
	if !isDevEnv() && os.Getenv("PGSSLMODE") == "" {
		sslMode = "require"
	}
	connStr := fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=%s", pgUser, pgPass, pgHost, pgDB, sslMode)
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Printf("warn: ping db failed: %v", err)
	}

	r := gin.Default()

	// Metrics
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	// Health
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// Auth
	r.POST("/auth/login", loginHandler)

	// Protected
	api := r.Group("/")
	api.Use(authMiddleware())
	{
		api.POST("/tasks", createTaskHandler)
		api.GET("/tasks", listTasksHandler)
	}

	// Agent status (internal)
	r.GET("/agents/status", func(c *gin.Context) {
		resp, err := agentHTTPClient.Get(agentURL + "/health")
		if err != nil {
			log.Printf("agent health check failed: %v", err)
			c.JSON(502, gin.H{"ok": false, "error": "agent unavailable"})
			return
		}
		defer resp.Body.Close()
		c.JSON(resp.StatusCode, gin.H{"agent_status": resp.Status})
	})

	log.Printf("backend listening on :%s (agent: %s)", port, agentURL)
	r.Run("0.0.0.0:" + port)
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func verifyPassword(stored, provided string) bool {
	if strings.HasPrefix(stored, "$2a$") || strings.HasPrefix(stored, "$2b$") || strings.HasPrefix(stored, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(provided)) == nil
	}
	if isDevEnv() && strings.EqualFold(os.Getenv("ALLOW_LEGACY_PLAINTEXT_PASSWORDS"), "true") {
		return subtle.ConstantTimeCompare([]byte(stored), []byte(provided)) == 1
	}
	return false
}

func loginHandler(c *gin.Context) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.BindJSON(&creds); err != nil {
		c.JSON(400, gin.H{"error": "invalid payload"})
		return
	}

	var user User
	row := db.QueryRow("SELECT id, password FROM users WHERE username=$1", creds.Username)
	if err := row.Scan(&user.ID, &user.Password); err != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}
	if !verifyPassword(user.Password, creds.Password) {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	// Create JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})
	s, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to sign token"})
		return
	}
	c.JSON(200, gin.H{"token": s})
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing auth"})
			return
		}
		var tokenString string
		fmt.Sscanf(auth, "Bearer %s", &tokenString)
		t, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(jwtSecret), nil
		})
		if err != nil || !t.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
			return
		}
		claims, ok := t.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token claims"})
			return
		}
		sub, ok := claims["sub"].(float64)
		if !ok {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid subject claim"})
			return
		}
		c.Set("user_id", int(sub))
		c.Next()
	}
}

func createTaskHandler(c *gin.Context) {
	var payload struct {
		Title string          `json:"title"`
		Input json.RawMessage `json:"input"`
	}
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": "invalid payload"})
		return
	}
	userID := c.GetInt("user_id")
	// Insert task
	var taskID int
	err := db.QueryRow("INSERT INTO tasks (title, input, user_id) VALUES ($1,$2,$3) RETURNING id", payload.Title, payload.Input, userID).Scan(&taskID)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to create task"})
		return
	}

	// Call agent
	body := map[string]interface{}{"task_id": taskID, "input": json.RawMessage(payload.Input)}
	b, _ := json.Marshal(body)
	resp, err := agentHTTPClient.Post(agentURL+"/run", "application/json", bytes.NewReader(b))
	if err != nil {
		updateTaskStatus(taskID, "failed")
		log.Printf("agent call failed for task %d: %v", taskID, err)
		c.JSON(502, gin.H{"error": "agent call failed"})
		return
	}
	defer resp.Body.Close()
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		updateTaskStatus(taskID, "failed")
		c.JSON(500, gin.H{"error": "invalid agent response"})
		return
	}
	// Store agent run
	resBytes, _ := json.Marshal(result)
	_, err = db.Exec("INSERT INTO agent_runs (task_id, result, status) VALUES ($1,$2,$3)", taskID, resBytes, "completed")
	if err != nil {
		log.Printf("failed to insert agent_run: %v", err)
	}
	updateTaskStatus(taskID, "completed")

	c.JSON(200, gin.H{"task_id": taskID, "agent": result})
}

// helper imports are handled above (bytes/io)

func updateTaskStatus(taskID int, status string) {
	_, err := db.Exec("UPDATE tasks SET status=$1 WHERE id=$2", status, taskID)
	if err != nil {
		log.Printf("failed to update task status: %v", err)
	}
}

func listTasksHandler(c *gin.Context) {
	rows, err := db.Query("SELECT id, title, input, status, created_at FROM tasks ORDER BY created_at DESC LIMIT 200")
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to query tasks"})
		return
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Input, &t.Status, &t.CreatedAt); err != nil {
			continue
		}
		out = append(out, t)
	}
	c.JSON(200, out)
}
