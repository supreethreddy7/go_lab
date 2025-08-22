package main

import (
    "log"
    "net/http"

    "github.com/example/go_lab/internal/collab"
)

func main() {
    hub := collab.NewHub()
    go hub.Run()

    http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
        collab.ServeWs(hub, w, r)
    })

    log.Println("Server running on :8080")
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        log.Fatal("ListenAndServe: ", err)
    }
}
