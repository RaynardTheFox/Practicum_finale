package api

import (
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func Init() {
	authPassword = os.Getenv("TODO_PASSWORD")

	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/signin", signinHandler)
	http.HandleFunc("/api/task", auth(taskHandler))
	http.HandleFunc("/api/task/done", auth(doneHandler))
	http.HandleFunc("/api/tasks", auth(tasksHandler))
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = parseDate(nowStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, err.Error())
			return
		}
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err = io.WriteString(w, next); err != nil {
		log.Printf("write nextdate response: %v", err)
	}
}
