package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/cors"
	"github.com/shimauma0312/socket-lab/chat"
	"github.com/shimauma0312/socket-lab/initializer"
	"github.com/shimauma0312/socket-lab/logger/applog"
	"github.com/shimauma0312/socket-lab/logger/loggen"
	"github.com/shimauma0312/socket-lab/ws"
)

var db *sql.DB

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"` // JSONには含めない
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	var user User
	err := db.QueryRow("SELECT id, username, password FROM users WHERE username = ?", req.Username).Scan(&user.ID, &user.Username, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	// 簡易的なパスワード比較（本番ではハッシュ化必須）
	if user.Password != req.Password {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// セッションクッキーの設定 (簡易実装)
	http.SetCookie(w, &http.Cookie{
		Name:     "user_id",
		Value:    fmt.Sprintf("%d", user.ID),
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Login successful"})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "user_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(-1 * time.Hour),
	})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Logout successful"})
}

// currentUser はCookieからログイン中のユーザーを取得する
func currentUser(r *http.Request) (User, error) {
	var user User
	cookie, err := r.Cookie("user_id")
	if err != nil {
		return user, err
	}
	err = db.QueryRow("SELECT id, username FROM users WHERE id = ?", cookie.Value).Scan(&user.ID, &user.Username)
	return user, err
}

// requireLogin はログイン中のユーザーだけを通す
func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := currentUser(r); err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	user, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func main() {
	db = initializer.InitDB()
	defer db.Close()

	// Hubはドメインごとに分ける(配信が混ざらないように)
	chatHub := ws.NewHub()
	go chatHub.Run()
	logHub := ws.NewHub()
	go logHub.Run()

	// ログはユーザー情報などとは別のDBに保存する
	logStore, err := applog.OpenStore("./logs.db")
	if err != nil {
		log.Fatal(err)
	}
	defer logStore.Close()

	logRecorder := applog.NewRecorder(logStore, logHub)

	logToken := os.Getenv("LOG_INGEST_TOKEN")
	if logToken == "" {
		log.Println("LOG_INGEST_TOKENが未設定のため、/api/logsはすべて拒否します")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", loginHandler)
	mux.HandleFunc("/api/logout", logoutHandler)
	mux.HandleFunc("/api/me", meHandler)
	mux.Handle("/api/logs", applog.NewIngest(logRecorder, logToken))
	mux.Handle("/api/loggen/", requireLogin(loggen.NewHandler(loggen.New(logRecorder.Record))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Socket Lab Backend Running")
	})
	mux.HandleFunc("/ws/chat", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWs(chatHub, chat.HandleMessage, w, r, db)
	})
	mux.HandleFunc("/ws/logs", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWs(logHub, applog.IgnoreMessage, w, r, db)
	})

	// CORS設定
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:13000", "http://localhost:3001"}, // フロントエンドのURL
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on :%s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
