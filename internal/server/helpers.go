package server

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/urlspace/api/internal/collection"
	"github.com/urlspace/api/internal/config"
	"github.com/urlspace/api/internal/subscription"
	"github.com/urlspace/api/internal/uow"
	"github.com/urlspace/api/internal/user"
	"uuid"
)

type responseLinkCollection struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type responseLinkTag struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type responseLink struct {
	ID          uuid.UUID               `json:"id"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	URL         string                  `json:"url"`
	Favourite   bool                    `json:"favourite"`
	ForLater    bool                    `json:"forLater"`
	Tags        []responseLinkTag       `json:"tags"`
	Collection  *responseLinkCollection `json:"collection"`
	CreatedAt   time.Time               `json:"createdAt"`
	UpdatedAt   time.Time               `json:"updatedAt"`
}

type responseCollection struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Public      bool      `json:"public"`
	Password    *string   `json:"password"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func newResponseLink(r uow.EnrichedLink) responseLink {
	var col *responseLinkCollection
	if r.Collection != nil {
		col = &responseLinkCollection{ID: r.Collection.ID, Name: r.Collection.Name}
	}
	tags := make([]responseLinkTag, len(r.Tags))
	for i, t := range r.Tags {
		tags[i] = responseLinkTag{ID: t.ID, Name: t.Name}
	}
	return responseLink{
		ID:          r.ID,
		Title:       r.Title,
		Description: r.Description,
		URL:         r.URL,
		Favourite:   r.Favourite,
		ForLater:    r.ForLater,
		Tags:        tags,
		Collection:  col,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func newResponseCollection(c collection.Collection, canPublish bool) responseCollection {
	var password *string
	if canPublish {
		password = c.Password
	}
	return responseCollection{
		ID:          c.ID,
		Name:        c.Name,
		Slug:        c.Slug,
		Description: c.Description,
		Public:      c.Public && canPublish,
		Password:    password,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

type responseTag struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type responseUser struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	IsAdmin     bool      `json:"isAdmin"`
	IsUnlimited bool      `json:"isUnlimited"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func newResponseUser(u user.User) responseUser {
	return responseUser{
		ID:          u.ID,
		Email:       u.Email,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		IsAdmin:     u.IsAdmin,
		IsUnlimited: u.IsUnlimited,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

type responseStats struct {
	LinksCount       int  `json:"linksCount"`
	LinksLimit       *int `json:"linksLimit"`
	CollectionsCount int  `json:"collectionsCount"`
	CollectionsLimit *int `json:"collectionsLimit"`
	TagsCount        int  `json:"tagsCount"`
	TagsLimit        *int `json:"tagsLimit"`
}

func newResponseStats(s user.Stats) responseStats {
	return responseStats{
		LinksCount:       s.LinksCount,
		LinksLimit:       s.LinksLimit,
		CollectionsCount: s.CollectionsCount,
		CollectionsLimit: s.CollectionsLimit,
		TagsCount:        s.TagsCount,
		TagsLimit:        s.TagsLimit,
	}
}

// responseUserAdmin intentionally omits the email-verification and
// password-reset token hashes. Even though they're stored as SHA-256 hex
// rather than usable tokens, the hash is still a secret-shaped piece of state
// that doesn't need to leave the server — admins can see "user has an active
// pending reset" via the *ExpiresAt fields below.
type responseUserAdmin struct {
	ID                              uuid.UUID  `json:"id"`
	Email                           string     `json:"email"`
	EmailVerified                   bool       `json:"emailVerified"`
	EmailVerificationTokenExpiresAt *time.Time `json:"emailVerificationTokenExpiresAt"`
	PasswordResetTokenExpiresAt     *time.Time `json:"passwordResetTokenExpiresAt"`
	Username                        string     `json:"username"`
	DisplayName                     string     `json:"displayName"`
	IsAdmin                         bool       `json:"isAdmin"`
	IsUnlimited                     bool       `json:"isUnlimited"`
	CreatedAt                       time.Time  `json:"createdAt"`
	UpdatedAt                       time.Time  `json:"updatedAt"`
}

func newResponseUserAdmin(u user.User) responseUserAdmin {
	return responseUserAdmin{
		ID:                              u.ID,
		Email:                           u.Email,
		EmailVerified:                   u.EmailVerified,
		EmailVerificationTokenExpiresAt: u.EmailVerificationTokenExpiresAt,
		PasswordResetTokenExpiresAt:     u.PasswordResetTokenExpiresAt,
		Username:                        u.Username,
		DisplayName:                     u.DisplayName,
		IsAdmin:                         u.IsAdmin,
		IsUnlimited:                     u.IsUnlimited,
		CreatedAt:                       u.CreatedAt,
		UpdatedAt:                       u.UpdatedAt,
	}
}

type responseToken struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	TokenSuffix string    `json:"tokenSuffix"`
	LastUsedAt  time.Time `json:"lastUsedAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func newResponseToken(t user.Token) responseToken {
	return responseToken{
		ID:          t.ID,
		Description: t.Description,
		TokenSuffix: t.TokenSuffix,
		LastUsedAt:  t.LastUsedAt,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

type responseSubscription struct {
	ID                uuid.UUID `json:"id"`
	Status            string    `json:"status"`
	IsActive          bool      `json:"isActive"`
	CurrentPeriodEnd  time.Time `json:"currentPeriodEnd"`
	CancelAtPeriodEnd bool      `json:"cancelAtPeriodEnd"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

func newResponseSubscription(s subscription.Subscription) responseSubscription {
	return responseSubscription{
		ID:                s.ID,
		Status:            s.Status,
		IsActive:          subscription.IsUnlimitedStatus(s.Status),
		CurrentPeriodEnd:  s.CurrentPeriodEnd,
		CancelAtPeriodEnd: s.CancelAtPeriodEnd,
		CreatedAt:         s.CreatedAt,
		UpdatedAt:         s.UpdatedAt,
	}
}

type responseSession struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	Current     bool      `json:"current"`
	ExpiresAt   time.Time `json:"expiresAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func newResponseSession(s user.Session, currentSessionID uuid.UUID) responseSession {
	return responseSession{
		ID:          s.ID,
		Description: s.Description,
		Current:     s.ID == currentSessionID,
		ExpiresAt:   s.ExpiresAt,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

// Request helpers

func resolveSession(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(config.SessionCookieName)
	if err != nil || cookie.Value == "" {
		return "", false
	}
	return cookie.Value, true
}

func resolveBearerToken(r *http.Request) (string, bool) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", false
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}

func getUserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(config.UserIDContextKey).(uuid.UUID)
	return id, ok
}

func getSessionIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(config.SessionIDContextKey).(uuid.UUID)
	return id, ok
}

func isUnlimitedPlanFromContext(ctx context.Context) bool {
	isUnlimited, _ := ctx.Value(config.IsUnlimitedContextKey).(bool)
	return isUnlimited
}

func isAdminFromContext(ctx context.Context) bool {
	isAdmin, _ := ctx.Value(config.IsAdminContextKey).(bool)
	return isAdmin
}

func canPublishFromContext(ctx context.Context) bool {
	return isUnlimitedPlanFromContext(ctx) || isAdminFromContext(ctx)
}

func isUnlimitedFromContext(ctx context.Context) bool {
	return isUnlimitedPlanFromContext(ctx) || isAdminFromContext(ctx)
}

// Decision (future me): cookie Domain is derived from r.Host so the same code
// works for local dev (localhost: empty Domain, host-only, shared across ports
// because cookies aren't port-scoped) and production (api.url.space: Domain
// "url.space" so url.space SSR can also read the cookie).
func setSessionCookie(w http.ResponseWriter, r *http.Request, value string, expires time.Time) {
	if expires.IsZero() {
		slog.ErrorContext(r.Context(), "setSessionCookie called with zero expires time, cookie not set")
		return
	}
	domain := "url.space"
	if strings.Contains(r.Host, "localhost") {
		domain = ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:     config.SessionCookieName,
		Value:    value,
		Expires:  expires,
		Path:     "/",
		Domain:   domain,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	domain := "url.space"
	if strings.Contains(r.Host, "localhost") {
		domain = ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:     config.SessionCookieName,
		MaxAge:   -1,
		Path:     "/",
		Domain:   domain,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// JSON response helpers

type errorResponse struct {
	Status string `json:"status"`
	Data   string `json:"data"`
}

func writeJSONSuccess(w http.ResponseWriter, statusCode int, res any) {
	w.WriteHeader(statusCode)
	_ = json.MarshalWrite(w, res)
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	_ = json.MarshalWrite(w, &errorResponse{
		Status: "error",
		Data:   message,
	})
}

func handleClientError(ctx context.Context, w http.ResponseWriter, err error, message string) {
	slog.WarnContext(ctx, "client error", slog.String("error", err.Error()), slog.String("message", message))
	writeJSONError(w, http.StatusBadRequest, message)
}

func handleServerError(ctx context.Context, w http.ResponseWriter, err error, message string) {
	// Decision (future me): context errors are transport conditions, mapped like the domain
	// mappers: a client disconnect is 499 (nginx/gRPC convention), a missed deadline is 504.
	// No log here: loggingMiddleware already records the request with its status.
	if errors.Is(err, context.Canceled) {
		writeJSONError(w, 499, "request cancelled")
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		writeJSONError(w, http.StatusGatewayTimeout, "request timeout")
		return
	}
	slog.ErrorContext(ctx, "server error", slog.String("error", err.Error()), slog.String("message", message))
	writeJSONError(w, http.StatusInternalServerError, "internal server error")
}
