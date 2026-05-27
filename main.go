package main

import (
    "database/sql"
    "encoding/json"
    "errors"
    "log/slog"
    "net/http"
    "os"
    "strconv"
    "time"

    "github.com/gorilla/mux"
    "github.com/joho/godotenv"
    "github.com/google/uuid"
    _ "modernc.org/sqlite"
)

type appConfig struct {
    port   string
    dbPath string
}

func loadConfig() *appConfig {
    _ = godotenv.Load()

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "./library.db"
    }

    return &appConfig{
        port:   port,
        dbPath: dbPath,
    }
}

type Book struct {
    ID     string `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
    ISBN   string `json:"isbn"`
    Year   int    `json:"year"`
    Status string `json:"status"`
}

type User struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    RegDate   time.Time `json:"registration_date"`
}

type Issue struct {
    ID         int64       `json:"id"`
    BookID     string      `json:"book_id"`
    UserID     string      `json:"user_id"`
    IssueDate  time.Time   `json:"issue_date"`
    DueDate    time.Time   `json:"due_date"`
    ReturnDate sql.NullTime `json:"return_date,omitempty"`
}

type bookRepository struct {
    db *sql.DB
}

func newBookRepository(db *sql.DB) *bookRepository {
    return &bookRepository{db: db}
}

func (r *bookRepository) create(b *Book) error {
    query := `INSERT INTO books (id, title, author, isbn, year, status) VALUES (?, ?, ?, ?, ?, ?)`
    _, err := r.db.Exec(query, b.ID, b.Title, b.Author, b.ISBN, b.Year, b.Status)
    return err
}

func (r *bookRepository) all(limit, offset int, author, status string) ([]Book, error) {
    query := `SELECT id, title, author, isbn, year, status FROM books WHERE 1=1`
    args := []interface{}{}
    if author != "" {
        query += " AND author = ?"
        args = append(args, author)
    }
    if status != "" {
        query += " AND status = ?"
        args = append(args, status)
    }
    query += " ORDER BY title LIMIT ? OFFSET ?"
    args = append(args, limit, offset)

    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var books []Book
    for rows.Next() {
        var b Book
        if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
            return nil, err
        }
        books = append(books, b)
    }
    return books, nil
}

func (r *bookRepository) byID(id string) (*Book, error) {
    query := `SELECT id, title, author, isbn, year, status FROM books WHERE id = ?`
    row := r.db.QueryRow(query, id)
    var b Book
    err := row.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &b, err
}

func (r *bookRepository) update(id string, b *Book) error {
    query := `UPDATE books SET title = ?, author = ?, isbn = ?, year = ? WHERE id = ?`
    _, err := r.db.Exec(query, b.Title, b.Author, b.ISBN, b.Year, id)
    return err
}

func (r *bookRepository) setStatus(id, status string) error {
    query := `UPDATE books SET status = ? WHERE id = ?`
    _, err := r.db.Exec(query, status, id)
    return err
}

type userRepository struct {
    db *sql.DB
}

func newUserRepository(db *sql.DB) *userRepository {
    return &userRepository{db: db}
}

func (r *userRepository) create(u *User) error {
    query := `INSERT INTO users (id, name, email, registration_date) VALUES (?, ?, ?, ?)`
    _, err := r.db.Exec(query, u.ID, u.Name, u.Email, u.RegDate)
    return err
}

func (r *userRepository) byID(id string) (*User, error) {
    query := `SELECT id, name, email, registration_date FROM users WHERE id = ?`
    row := r.db.QueryRow(query, id)
    var u User
    err := row.Scan(&u.ID, &u.Name, &u.Email, &u.RegDate)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &u, err
}

type issueRepository struct {
    db *sql.DB
}

func newIssueRepository(db *sql.DB) *issueRepository {
    return &issueRepository{db: db}
}

func (r *issueRepository) create(i *Issue) error {
    query := `INSERT INTO issues (book_id, user_id, issue_date, due_date) VALUES (?, ?, ?, ?)`
    result, err := r.db.Exec(query, i.BookID, i.UserID, i.IssueDate, i.DueDate)
    if err != nil {
        return err
    }
    id, _ := result.LastInsertId()
    i.ID = id
    return nil
}

func (r *issueRepository) findActive(bookID, userID string) (*Issue, error) {
    query := `SELECT id, book_id, user_id, issue_date, due_date, return_date 
              FROM issues 
              WHERE book_id = ? AND user_id = ? AND return_date IS NULL`
    row := r.db.QueryRow(query, bookID, userID)
    var i Issue
    err := row.Scan(&i.ID, &i.BookID, &i.UserID, &i.IssueDate, &i.DueDate, &i.ReturnDate)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &i, err
}

func (r *issueRepository) setReturnDate(id int64, returnDate time.Time) error {
    query := `UPDATE issues SET return_date = ? WHERE id = ?`
    _, err := r.db.Exec(query, returnDate, id)
    return err
}

func (r *issueRepository) getBooksByUser(userID string) ([]Book, error) {
    query := `SELECT b.id, b.title, b.author, b.isbn, b.year, b.status 
              FROM books b 
              JOIN issues i ON b.id = i.book_id 
              WHERE i.user_id = ? AND i.return_date IS NULL`
    rows, err := r.db.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var books []Book
    for rows.Next() {
        var b Book
        if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
            return nil, err
        }
        books = append(books, b)
    }
    return books, nil
}

type bookService struct {
    repo *bookRepository
}

func newBookService(repo *bookRepository) *bookService {
    return &bookService{repo: repo}
}

func (s *bookService) add(title, author, isbn string, year int) (*Book, error) {
    if title == "" || author == "" || isbn == "" || year <= 0 {
        return nil, errors.New("invalid book data")
    }
    b := &Book{
        ID:     uuid.New().String(),
        Title:  title,
        Author: author,
        ISBN:   isbn,
        Year:   year,
        Status: "Available",
    }
    if err := s.repo.create(b); err != nil {
        return nil, err
    }
    return b, nil
}

func (s *bookService) list(limit, offset int, author, status string) ([]Book, error) {
    if limit <= 0 {
        limit = 10
    }
    if offset < 0 {
        offset = 0
    }
    return s.repo.all(limit, offset, author, status)
}

func (s *bookService) get(id string) (*Book, error) {
    b, err := s.repo.byID(id)
    if err != nil {
        return nil, err
    }
    if b == nil {
        return nil, errors.New("book not found")
    }
    return b, nil
}

func (s *bookService) modify(id, title, author, isbn string, year int) (*Book, error) {
    b, err := s.repo.byID(id)
    if err != nil || b == nil {
        return nil, errors.New("book not found")
    }
    if title != "" {
        b.Title = title
    }
    if author != "" {
        b.Author = author
    }
    if isbn != "" {
        b.ISBN = isbn
    }
    if year > 0 {
        b.Year = year
    }
    if err := s.repo.update(id, b); err != nil {
        return nil, err
    }
    return b, nil
}

type userService struct {
    userRepo  *userRepository
    issueRepo *issueRepository
}

func newUserService(userRepo *userRepository, issueRepo *issueRepository) *userService {
    return &userService{userRepo: userRepo, issueRepo: issueRepo}
}

func (s *userService) register(name, email string) (*User, error) {
    if name == "" || email == "" {
        return nil, errors.New("name and email required")
    }
    u := &User{
        ID:      uuid.New().String(),
        Name:    name,
        Email:   email,
        RegDate: time.Now(),
    }
    if err := s.userRepo.create(u); err != nil {
        return nil, err
    }
    return u, nil
}

func (s *userService) getUserBooks(userID string) ([]Book, error) {
    u, err := s.userRepo.byID(userID)
    if err != nil || u == nil {
        return nil, errors.New("user not found")
    }
    return s.issueRepo.getBooksByUser(userID)
}

type issueService struct {
    db        *sql.DB
    bookRepo  *bookRepository
    userRepo  *userRepository
    issueRepo *issueRepository
}

func newIssueService(db *sql.DB, bookRepo *bookRepository, userRepo *userRepository, issueRepo *issueRepository) *issueService {
    return &issueService{
        db:        db,
        bookRepo:  bookRepo,
        userRepo:  userRepo,
        issueRepo: issueRepo,
    }
}

func (s *issueService) issue(bookID, userID string) error {
    book, err := s.bookRepo.byID(bookID)
    if err != nil {
        return err
    }
    if book == nil {
        return errors.New("book not found")
    }
    if book.Status != "Available" {
        return errors.New("book already issued")
    }

    user, err := s.userRepo.byID(userID)
    if err != nil || user == nil {
        return errors.New("user not found")
    }

    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    if _, err := tx.Exec("UPDATE books SET status = 'Issued' WHERE id = ?", bookID); err != nil {
        return err
    }
    if _, err := tx.Exec("INSERT INTO issues (book_id, user_id, issue_date, due_date) VALUES (?, ?, ?, ?)",
        bookID, userID, time.Now(), time.Now().AddDate(0, 0, 14)); err != nil {
        return err
    }
    return tx.Commit()
}

func (s *issueService) ret(bookID, userID string) error {
    active, err := s.issueRepo.findActive(bookID, userID)
    if err != nil || active == nil {
        return errors.New("no active issue found")
    }
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    if _, err := tx.Exec("UPDATE issues SET return_date = ? WHERE id = ?", time.Now(), active.ID); err != nil {
        return err
    }
    if _, err := tx.Exec("UPDATE books SET status = 'Available' WHERE id = ?", bookID); err != nil {
        return err
    }
    return tx.Commit()
}

type bookHandlers struct {
    svc *bookService
    log *slog.Logger
}

func (h *bookHandlers) create(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Title  string `json:"title"`
        Author string `json:"author"`
        ISBN   string `json:"isbn"`
        Year   int    `json:"year"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }
    book, err := h.svc.add(req.Title, req.Author, req.ISBN, req.Year)
    if err != nil {
        h.log.Error("create book", "error", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(book)
}

func (h *bookHandlers) list(w http.ResponseWriter, r *http.Request) {
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
    author := r.URL.Query().Get("author")
    status := r.URL.Query().Get("status")
    books, err := h.svc.list(limit, offset, author, status)
    if err != nil {
        h.log.Error("list books", "error", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books)
}

func (h *bookHandlers) get(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    book, err := h.svc.get(id)
    if err != nil {
        if err.Error() == "book not found" {
            http.Error(w, "not found", http.StatusNotFound)
            return
        }
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(book)
}

func (h *bookHandlers) update(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var req struct {
        Title  string `json:"title"`
        Author string `json:"author"`
        ISBN   string `json:"isbn"`
        Year   int    `json:"year"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }
    book, err := h.svc.modify(id, req.Title, req.Author, req.ISBN, req.Year)
    if err != nil {
        if err.Error() == "book not found" {
            http.Error(w, "not found", http.StatusNotFound)
            return
        }
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(book)
}

type userHandlers struct {
    svc *userService
    log *slog.Logger
}

func (h *userHandlers) register(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Name  string `json:"name"`
        Email string `json:"email"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }
    user, err := h.svc.register(req.Name, req.Email)
    if err != nil {
        h.log.Error("register user", "error", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}

func (h *userHandlers) getUserBooks(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    books, err := h.svc.getUserBooks(id)
    if err != nil {
        if err.Error() == "user not found" {
            http.Error(w, "user not found", http.StatusNotFound)
            return
        }
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books)
}

type issueHandlers struct {
    svc *issueService
    log *slog.Logger
}

func (h *issueHandlers) issue(w http.ResponseWriter, r *http.Request) {
    var req struct {
        BookID string `json:"book_id"`
        UserID string `json:"user_id"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }
    if err := h.svc.issue(req.BookID, req.UserID); err != nil {
        h.log.Error("issue", "error", err)
        status := http.StatusBadRequest
        if err.Error() == "book not found" || err.Error() == "user not found" {
            status = http.StatusNotFound
        }
        http.Error(w, err.Error(), status)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func (h *issueHandlers) ret(w http.ResponseWriter, r *http.Request) {
    var req struct {
        BookID string `json:"book_id"`
        UserID string `json:"user_id"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }
    if err := h.svc.ret(req.BookID, req.UserID); err != nil {
        h.log.Error("return", "error", err)
        status := http.StatusBadRequest
        if err.Error() == "no active issue found" {
            status = http.StatusNotFound
        }
        http.Error(w, err.Error(), status)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

type statusRecorder struct {
    http.ResponseWriter
    status int
}

func (sr *statusRecorder) WriteHeader(code int) {
    sr.status = code
    sr.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(log *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
            next.ServeHTTP(rec, r)
            log.Info("request",
                "method", r.Method,
                "path", r.URL.Path,
                "status", rec.status,
                "duration_ms", time.Since(start).Milliseconds(),
                "client_ip", r.RemoteAddr,
            )
        })
    }
}

func initDB(db *sql.DB) error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS books (
            id TEXT PRIMARY KEY,
            title TEXT NOT NULL,
            author TEXT NOT NULL,
            isbn TEXT NOT NULL UNIQUE,
            year INTEGER NOT NULL,
            status TEXT CHECK(status IN ('Available','Issued')) NOT NULL DEFAULT 'Available'
        );`,
        `CREATE TABLE IF NOT EXISTS users (
            id TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            email TEXT NOT NULL UNIQUE,
            registration_date DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        );`,
        `CREATE TABLE IF NOT EXISTS issues (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            book_id TEXT NOT NULL,
            user_id TEXT NOT NULL,
            issue_date DATETIME NOT NULL,
            due_date DATETIME NOT NULL,
            return_date DATETIME,
            FOREIGN KEY(book_id) REFERENCES books(id),
            FOREIGN KEY(user_id) REFERENCES users(id)
        );`,
        `CREATE INDEX IF NOT EXISTS idx_books_author ON books(author);`,
        `CREATE INDEX IF NOT EXISTS idx_books_status ON books(status);`,
        `CREATE INDEX IF NOT EXISTS idx_issues_user_id ON issues(user_id);`,
        `CREATE INDEX IF NOT EXISTS idx_issues_book_id ON issues(book_id);`,
    }
    for _, q := range queries {
        if _, err := db.Exec(q); err != nil {
            return err
        }
    }
    return nil
}

func main() {
    cfg := loadConfig()

    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    db, err := sql.Open("sqlite", cfg.dbPath)
    if err != nil {
        logger.Error("db open", "error", err)
        os.Exit(1)
    }
    defer db.Close()

    if err := initDB(db); err != nil {
        logger.Error("migration", "error", err)
        os.Exit(1)
    }

    bookRepo := newBookRepository(db)
    userRepo := newUserRepository(db)
    issueRepo := newIssueRepository(db)

    bookSvc := newBookService(bookRepo)
    userSvc := newUserService(userRepo, issueRepo)
    issueSvc := newIssueService(db, bookRepo, userRepo, issueRepo)

    bookHand := &bookHandlers{svc: bookSvc, log: logger}
    userHand := &userHandlers{svc: userSvc, log: logger}
    issueHand := &issueHandlers{svc: issueSvc, log: logger}

    r := mux.NewRouter()
    r.Use(loggingMiddleware(logger))

    r.HandleFunc("/books", bookHand.create).Methods("POST")
    r.HandleFunc("/books", bookHand.list).Methods("GET")
    r.HandleFunc("/books/{id}", bookHand.get).Methods("GET")
    r.HandleFunc("/books/{id}", bookHand.update).Methods("PUT")

    r.HandleFunc("/users", userHand.register).Methods("POST")
    r.HandleFunc("/users/{id}/books", userHand.getUserBooks).Methods("GET")

    r.HandleFunc("/issues", issueHand.issue).Methods("POST")
    r.HandleFunc("/returns", issueHand.ret).Methods("POST")

    addr := ":" + cfg.port
    logger.Info("server started", "address", addr)
    if err := http.ListenAndServe(addr, r); err != nil {
        logger.Error("server failed", "error", err)
        os.Exit(1)
    }
}