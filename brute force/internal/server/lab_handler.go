package server

import (
	"net/http"
	"sync"
	"time"

	"route-bot/pkg/logger"

	"github.com/gin-gonic/gin"
)

const (
	correctLogin         = "admin"
	correctPassword      = "1234"
	maxProtectedAttempts = 5
	protectedDelay       = 1200 * time.Millisecond
	protectedBlockWindow = 45 * time.Second
)

type LabHandler struct {
	logger   *logger.Logger
	attempts *attemptStore
}

type attemptStore struct {
	mu      sync.Mutex
	records map[string]attemptRecord
}

type attemptRecord struct {
	Failures     int
	BlockedUntil time.Time
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type loginResponse struct {
	Mode              string `json:"mode"`
	Success           bool   `json:"success"`
	Message           string `json:"message"`
	Login             string `json:"login"`
	AttemptsUsed      int    `json:"attempts_used,omitempty"`
	AttemptsRemaining int    `json:"attempts_remaining,omitempty"`
	Blocked           bool   `json:"blocked"`
	BlockedUntil      string `json:"blocked_until,omitempty"`
	DelayMs           int64  `json:"delay_ms,omitempty"`
}

type stateResponse struct {
	IP                string `json:"ip"`
	AttemptsUsed      int    `json:"attempts_used"`
	AttemptsRemaining int    `json:"attempts_remaining"`
	Blocked           bool   `json:"blocked"`
	BlockedUntil      string `json:"blocked_until,omitempty"`
}

type attemptSnapshot struct {
	AttemptsUsed      int
	AttemptsRemaining int
	Blocked           bool
	BlockedUntil      string
}

func NewLabHandler(appLogger *logger.Logger) *LabHandler {
	return &LabHandler{
		logger: appLogger,
		attempts: &attemptStore{
			records: make(map[string]attemptRecord),
		},
	}
}

func (h *LabHandler) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", h.health)
	router.POST("/api/login/vulnerable", h.vulnerableLogin)
	router.POST("/api/login/protected", h.protectedLogin)
	router.GET("/api/login/protected/state", h.protectedState)
	router.POST("/api/login/protected/reset", h.resetProtectedState)
	h.registerWebRoutes(router)
}

func (h *LabHandler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"lab":    "brute-force",
	})
}

func (h *LabHandler) vulnerableLogin(c *gin.Context) {
	req, ok := bindLoginRequest(c)
	if !ok {
		return
	}

	if req.Login == correctLogin && req.Password == correctPassword {
		c.JSON(http.StatusOK, loginResponse{
			Mode:    "vulnerable",
			Success: true,
			Message: "Welcome! Credentials accepted.",
			Login:   req.Login,
		})
		return
	}

	c.JSON(http.StatusUnauthorized, loginResponse{
		Mode:    "vulnerable",
		Success: false,
		Message: "Invalid credentials",
		Login:   req.Login,
	})
}

func (h *LabHandler) protectedLogin(c *gin.Context) {
	req, ok := bindLoginRequest(c)
	if !ok {
		return
	}

	ip := c.ClientIP()
	time.Sleep(protectedDelay)

	snapshot := h.attempts.snapshot(ip)
	if snapshot.Blocked {
		c.JSON(http.StatusTooManyRequests, loginResponse{
			Mode:              "protected",
			Success:           false,
			Message:           "Too many attempts. Access is temporarily blocked.",
			Login:             req.Login,
			AttemptsUsed:      snapshot.AttemptsUsed,
			AttemptsRemaining: snapshot.AttemptsRemaining,
			Blocked:           true,
			BlockedUntil:      snapshot.BlockedUntil,
			DelayMs:           protectedDelay.Milliseconds(),
		})
		return
	}

	if req.Login == correctLogin && req.Password == correctPassword {
		h.attempts.clear(ip)
		c.JSON(http.StatusOK, loginResponse{
			Mode:              "protected",
			Success:           true,
			Message:           "Welcome! Credentials accepted.",
			Login:             req.Login,
			AttemptsRemaining: maxProtectedAttempts,
			DelayMs:           protectedDelay.Milliseconds(),
		})
		return
	}

	snapshot = h.attempts.registerFailure(ip)
	statusCode := http.StatusUnauthorized
	message := "Invalid credentials"
	if snapshot.Blocked {
		statusCode = http.StatusTooManyRequests
		message = "Too many attempts. Access is temporarily blocked."
	}

	c.JSON(statusCode, loginResponse{
		Mode:              "protected",
		Success:           false,
		Message:           message,
		Login:             req.Login,
		AttemptsUsed:      snapshot.AttemptsUsed,
		AttemptsRemaining: snapshot.AttemptsRemaining,
		Blocked:           snapshot.Blocked,
		BlockedUntil:      snapshot.BlockedUntil,
		DelayMs:           protectedDelay.Milliseconds(),
	})
}

func (h *LabHandler) protectedState(c *gin.Context) {
	ip := c.ClientIP()
	snapshot := h.attempts.snapshot(ip)

	c.JSON(http.StatusOK, stateResponse{
		IP:                ip,
		AttemptsUsed:      snapshot.AttemptsUsed,
		AttemptsRemaining: snapshot.AttemptsRemaining,
		Blocked:           snapshot.Blocked,
		BlockedUntil:      snapshot.BlockedUntil,
	})
}

func (h *LabHandler) resetProtectedState(c *gin.Context) {
	ip := c.ClientIP()
	h.attempts.clear(ip)

	c.JSON(http.StatusOK, gin.H{
		"message": "Protected state was reset for the current client.",
		"ip":      ip,
	})
}

func bindLoginRequest(c *gin.Context) (loginRequest, bool) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return loginRequest{}, false
	}

	if req.Login == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "fields 'login' and 'password' are required",
		})
		return loginRequest{}, false
	}

	return req, true
}

func (s *attemptStore) snapshot(ip string) attemptSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := s.currentRecord(ip)
	return buildSnapshot(record)
}

func (s *attemptStore) registerFailure(ip string) attemptSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := s.currentRecord(ip)
	record.Failures++
	if record.Failures >= maxProtectedAttempts {
		record.BlockedUntil = time.Now().Add(protectedBlockWindow)
	}
	s.records[ip] = record

	return buildSnapshot(record)
}

func (s *attemptStore) clear(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.records, ip)
}

func (s *attemptStore) currentRecord(ip string) attemptRecord {
	record := s.records[ip]
	if !record.BlockedUntil.IsZero() && time.Now().After(record.BlockedUntil) {
		record = attemptRecord{}
		s.records[ip] = record
	}
	return record
}

func buildSnapshot(record attemptRecord) attemptSnapshot {
	remaining := maxProtectedAttempts - record.Failures
	if remaining < 0 {
		remaining = 0
	}

	blocked := !record.BlockedUntil.IsZero() && time.Now().Before(record.BlockedUntil)
	blockedUntil := ""
	if blocked {
		blockedUntil = record.BlockedUntil.Format(time.RFC3339)
	}

	return attemptSnapshot{
		AttemptsUsed:      record.Failures,
		AttemptsRemaining: remaining,
		Blocked:           blocked,
		BlockedUntil:      blockedUntil,
	}
}
