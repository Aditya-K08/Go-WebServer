package main

import (
    "encoding/json"
    "io"
    "log"
    "net/http"
    "strconv"
    "sync"
)

type Post struct {
    Id      int    `json:"id"`
    Content string `json:"content"`
}

var (
    posts   = make(map[int]Post)
    nextId  = 1
    postsMu sync.Mutex
)

func postsHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case "GET":
        handleGetPosts(w, r)
    case "POST":
        handleCreatePost(w, r)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.URL.Path[len("/posts/"):])
    if err != nil {
        http.Error(w, "Invalid post ID", http.StatusBadRequest)
        return
    }
    switch r.Method {
    case "GET":
        handleGetPost(w, r, id)
    case "PUT":
        handleUpdatePost(w, r, id)
    case "DELETE":
        handleDeletePost(w, r, id)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

func handleGetPosts(w http.ResponseWriter, r *http.Request) {
    postsMu.Lock()
    defer postsMu.Unlock()

    ps := make([]Post, 0, len(posts))
    for _, post := range posts {
        ps = append(ps, post)
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(ps)
}

func handleCreatePost(w http.ResponseWriter, r *http.Request) {
    var p Post
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "Failed to read request body", http.StatusInternalServerError)
        return
    }
    if err := json.Unmarshal(body, &p); err != nil {
        http.Error(w, "Failed to parse JSON", http.StatusBadRequest)
        return
    }
    postsMu.Lock()
    defer postsMu.Unlock()

    p.Id = nextId
    posts[nextId] = p
    nextId++

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(p)
}

func handleGetPost(w http.ResponseWriter, r *http.Request, id int) {
    postsMu.Lock()
    defer postsMu.Unlock()

    p, ok := posts[id]
    if !ok {
        http.Error(w, "Post not found", http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(p)
}

func handleUpdatePost(w http.ResponseWriter, r *http.Request, id int) {
    var p Post
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "Failed to read request body", http.StatusInternalServerError)
        return
    }
    if err := json.Unmarshal(body, &p); err != nil {
        http.Error(w, "Failed to parse JSON", http.StatusBadRequest)
        return
    }

    postsMu.Lock()
    defer postsMu.Unlock()

    _, ok := posts[id]
    if !ok {
        http.Error(w, "Post not found", http.StatusNotFound)
        return
    }

    p.Id = id
    posts[id] = p

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(p)
}

func handleDeletePost(w http.ResponseWriter, r *http.Request, id int) {
    postsMu.Lock()
    defer postsMu.Unlock()

    _, ok := posts[id]
    if !ok {
        http.Error(w, "Post not found", http.StatusNotFound)
        return
    }

    delete(posts, id)
    w.WriteHeader(http.StatusOK)
}

func main() {
    http.HandleFunc("/posts", postsHandler)
    http.HandleFunc("/posts/", PostHandler)
    log.Println("Starting server on port 8080...")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
