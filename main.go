package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

func main(){
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	http.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request){
		ctx := r.Context()
		id := r.URL.Query().Get("id")
		if id == ""{
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}
		key := "user" + id
		if r.Method == http.MethodGet{
			val, err := rdb.Get(ctx, key).Result()
			if err == nil{
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]string{
					"source": "cache",
					"data":   "data",
				})
				return
			}

			if err == redis.Nil{
				time.Sleep(500 * time.Millisecond)
				rdb.Set(ctx, key, val, 30*time.Second)
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]string{
					"source": "database",
					"data":   "data",
				})
				return
			}
		}

		if r.Method == http.MethodPost{
			//update db
			rdb.Del(ctx, key)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "user updated, cache cleared",
			})
			return
		}

		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})
	log.Println("Server listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}