package server

import (
	"net/http"
	"time"

	"github.com/urlspace/api/internal/collection"
	"github.com/urlspace/api/internal/link"
	"github.com/urlspace/api/internal/subscription"
	"github.com/urlspace/api/internal/tag"
	"github.com/urlspace/api/internal/uow"
	"github.com/urlspace/api/internal/user"
)

func New(port string, siteURL string, dashboardURL string, userSvc *user.Service, linkSvc *link.Service, tagSvc *tag.Service, collectionSvc *collection.Service, subscriptionSvc *subscription.Service, uowSvc *uow.Service) *http.Server {
	// routes
	mux := http.NewServeMux()

	sessionAuth := authMiddleware(userSvc, AuthConfig{UseSession: true, UseToken: false})
	sessionOrTokenAuth := authMiddleware(userSvc, AuthConfig{UseSession: true, UseToken: true})

	// not found
	mux.HandleFunc("/", handleNotFound)

	// status
	mux.HandleFunc("GET /v1/status", handleStatus)

	// Usernames share the first segment after /public/ with any future public
	// endpoint, so new names like /public/search must be reserved usernames too.
	mux.HandleFunc("GET /v1/public/{username}", handlePublicUserGet(userSvc))
	mux.HandleFunc("GET /v1/public/{username}/{slug}", handlePublicCollectionGet(collectionSvc))

	// auth
	mux.HandleFunc("POST /v1/auth/signup", handleAuthSignup(userSvc))
	mux.HandleFunc("POST /v1/auth/signin", handleAuthSignin(userSvc))
	mux.HandleFunc("POST /v1/auth/verify", handleAuthVerify(userSvc))
	mux.HandleFunc("POST /v1/auth/resend-verification", handleAuthResendVerification(userSvc))
	mux.HandleFunc("POST /v1/auth/reset-password-request", handleAuthResetPasswordRequest(userSvc))
	mux.HandleFunc("POST /v1/auth/reset-password-confirm", handleAuthResetPasswordConfirm(userSvc))
	mux.Handle("POST /v1/auth/signout", sessionAuth(handleAuthSignout(userSvc)))

	// me
	mux.Handle("GET /v1/me", sessionOrTokenAuth(handleMeGet(userSvc)))
	mux.Handle("POST /v1/me/update-display-name", sessionAuth(handleMeUpdateDisplayName(userSvc)))
	mux.Handle("POST /v1/me/update-username", sessionAuth(handleMeUpdateUsername(userSvc)))
	mux.Handle("POST /v1/me/update-email", sessionAuth(handleMeUpdateEmail(userSvc)))
	mux.Handle("POST /v1/me/update-email-confirm", sessionAuth(handleMeUpdateEmailConfirm(userSvc)))
	mux.Handle("POST /v1/me/update-password", sessionAuth(handleMeUpdatePassword(userSvc)))
	mux.Handle("DELETE /v1/me", sessionAuth(handleMeDelete(userSvc)))

	// links (protected)
	mux.Handle("GET /v1/links", sessionOrTokenAuth(handleLinksList(uowSvc)))
	mux.Handle("GET /v1/links/{id}", sessionOrTokenAuth(handleLinksGet(uowSvc)))
	mux.Handle("POST /v1/links", sessionOrTokenAuth(handleLinksCreate(uowSvc)))
	mux.Handle("PUT /v1/links/{id}", sessionOrTokenAuth(handleLinksUpdate(uowSvc)))
	mux.Handle("DELETE /v1/links/{id}", sessionOrTokenAuth(handleLinksDelete(uowSvc)))

	// tags (protected)
	mux.Handle("GET /v1/tags", sessionOrTokenAuth(handleTagsList(tagSvc)))
	mux.Handle("POST /v1/tags", sessionOrTokenAuth(handleTagsCreate(tagSvc)))
	mux.Handle("PUT /v1/tags/{id}", sessionOrTokenAuth(handleTagsUpdate(tagSvc)))
	mux.Handle("DELETE /v1/tags/{id}", sessionOrTokenAuth(handleTagsDelete(tagSvc)))

	// collections (protected)
	mux.Handle("GET /v1/collections", sessionOrTokenAuth(handleCollectionsList(collectionSvc)))
	mux.Handle("GET /v1/collections/{id}", sessionOrTokenAuth(handleCollectionsGet(collectionSvc)))
	mux.Handle("POST /v1/collections", sessionOrTokenAuth(handleCollectionsCreate(collectionSvc)))
	mux.Handle("POST /v1/collections/{id}/clone", sessionAuth(handleCollectionsClone(collectionSvc)))
	mux.Handle("PUT /v1/collections/{id}", sessionOrTokenAuth(handleCollectionsUpdate(collectionSvc)))
	mux.Handle("DELETE /v1/collections/{id}", sessionOrTokenAuth(handleCollectionsDelete(collectionSvc)))

	// tools (protected)
	mux.Handle("POST /v1/tools/import", sessionAuth(handleToolsImport(uowSvc)))
	mux.Handle("POST /v1/tools/metadata", sessionOrTokenAuth(handleToolsMetadata(linkSvc)))

	// sessions (session-only — session management requires an active session)
	mux.Handle("GET /v1/sessions", sessionAuth(handleSessionsList(userSvc)))
	mux.Handle("DELETE /v1/sessions/{id}", sessionAuth(handleSessionsDelete(userSvc)))
	mux.Handle("DELETE /v1/sessions", sessionAuth(handleSessionsDeleteAll(userSvc)))

	// tokens (session-only — token management requires an active session)
	mux.Handle("POST /v1/tokens", sessionAuth(handleTokensCreate(userSvc)))
	mux.Handle("GET /v1/tokens", sessionAuth(handleTokensList(userSvc)))
	mux.Handle("GET /v1/tokens/{id}", sessionAuth(handleTokensGet(userSvc)))
	mux.Handle("DELETE /v1/tokens/{id}", sessionAuth(handleTokensDelete(userSvc)))
	mux.Handle("DELETE /v1/tokens", sessionAuth(handleTokensDeleteAll(userSvc)))

	// subscriptions
	mux.Handle("GET /v1/subscriptions", sessionAuth(handleSubscriptionsList(subscriptionSvc)))
	mux.Handle("POST /v1/subscriptions/checkout", sessionAuth(handleSubscriptionsCheckout(userSvc, subscriptionSvc)))
	mux.Handle("POST /v1/subscriptions/portal", sessionAuth(handleSubscriptionsPortal(subscriptionSvc)))
	mux.HandleFunc("POST /v1/subscriptions/webhook", handleSubscriptionsWebhook(subscriptionSvc, uowSvc))

	// users (admin only)
	mux.Handle("GET /v1/admin/users", sessionAuth(adminMiddleware(handleUsersList(userSvc))))
	mux.Handle("GET /v1/admin/users/{id}", sessionAuth(adminMiddleware(handleUsersGet(userSvc))))
	mux.Handle("POST /v1/admin/users", sessionAuth(adminMiddleware(handleUsersCreate(userSvc))))
	mux.Handle("DELETE /v1/admin/users/{id}", sessionAuth(adminMiddleware(handleUsersDelete(userSvc))))

	// apply middlewares
	stack := middlewareStack(
		loggingMiddleware,
		commonHeadersMiddleware(siteURL, dashboardURL),
		recoveryMiddleware,
		maxBodySizeMiddleware,
		requireJSONMiddleware,
	)

	return &http.Server{
		Addr:              ":" + port,
		Handler:           stack(mux),
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}
