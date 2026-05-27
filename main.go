package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

//go:embed index.html
var content embed.FS

// توکن اصلی برای احراز هویت سرورها (باید با توکن داخل اسکریپت لینوکس یکی باشد)
const MASTER_TOKEN = "s04jdgGt3OPms3EIVFaE1BY8nF2nU394qgljM3w1L+U="

type RegisteredNode struct {
	IP        string    `gorm:"primaryKey" json:"ip"`
	Role      string    `json:"role"`
	AuthToken string    `json:"-"`
	CreatedAt time.Time `json:"-"`
}

type NodeData struct {
	IP       string  `json:"ip"`
	Role     string  `json:"role"`
	CPU      float64 `json:"cpu"`
	RAM      float64 `json:"ram"`
	LiveRX   int64   `json:"live_rx"`
	LiveTX   int64   `json:"live_tx"`
	TotalRX  int64   `json:"total_rx"`
	TotalTX  int64   `json:"total_tx"`
	LastSeen int64   `json:"last_seen"`
}

var db *gorm.DB
var liveNodes sync.Map

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("panel.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	db.AutoMigrate(&RegisteredNode{})
}

func main() {
	initDB()

	// 1. Dashboard Web UI
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html, _ := content.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html")
		w.Write(html)
	})

	// 2. API: Receive Live Stats & Auto-Register Nodes
	http.HandleFunc("/api/report", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != MASTER_TOKEN {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var data NodeData
		json.NewDecoder(r.Body).Decode(&data)
		data.LastSeen = time.Now().Unix()

		// Auto-Register Node in SQLite if it doesn't exist
		var node RegisteredNode
		if err := db.Where("ip = ?", data.IP).First(&node).Error; err != nil {
			db.Create(&RegisteredNode{IP: data.IP, Role: data.Role, AuthToken: MASTER_TOKEN, CreatedAt: time.Now()})
			fmt.Printf("✅ New Node Registered: %s (%s)\n", data.IP, data.Role)
		}

		liveNodes.Store(data.IP, data)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// 3. API: Dynamic HAProxy Config Generator
	http.HandleFunc("/api/config/haproxy", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != MASTER_TOKEN {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		var coreNodes []RegisteredNode
		db.Where("role LIKE ?", "%Core%").Find(&coreNodes)

		configLines := ""
		for i, core := range coreNodes {
			configLines += fmt.Sprintf("    server core_%d %s:8443 maxconn 250000 check inter 2000 rise 2 fall 3\n", i+1, core.IP)
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(configLines))
	})

	// 4. API: Send Dashboard Data
	http.HandleFunc("/api/nodes", func(w http.ResponseWriter, r *http.Request) {
		var registeredNodes []RegisteredNode
		db.Find(&registeredNodes)
		result := make(map[string]NodeData)

		for _, rn := range registeredNodes {
			if liveData, ok := liveNodes.Load(rn.IP); ok {
				result[rn.IP] = liveData.(NodeData)
			} else {
				result[rn.IP] = NodeData{IP: rn.IP, Role: rn.Role, LastSeen: 0}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	fmt.Println("🚀 Control Plane running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
