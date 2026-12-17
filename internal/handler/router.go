package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/security"
	"repotif/internal/service"
)

// RouterDeps holds dependencies required by the HTTP router and handlers.
type RouterDeps struct {
	AllowedOrigins     []string
	JWTManager         *security.JWTManager
	AuthService        *service.AuthService
	AdminService       *service.AdminService
	CatalogService     *service.CatalogService
	FileService        *service.FileService
	MaxThesisEbookMB   int64
	MaxDefaultUploadMB int64
}

// NewRouter constructs the root HTTP router for /api/v1.
func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recover)
	r.Use(middleware.Logger)
	r.Use(middleware.CORS(deps.AllowedOrigins))

	r.Route("/api/v1", func(v1 chi.Router) {
		v1.Get("/health", handleHealth)

		if deps.AuthService != nil && deps.JWTManager != nil {
			authH := NewAuthHandler(deps.AuthService)
			v1.Route("/auth", func(ar chi.Router) {
				ar.Post("/login", authH.Login)
				ar.Post("/refresh", authH.Refresh)
				ar.Group(func(pr chi.Router) {
					pr.Use(middleware.Authenticated(deps.JWTManager))
					pr.Post("/logout", authH.Logout)
					pr.Get("/me", authH.Me)
					pr.Put("/me/password", authH.ChangePassword)
				})
			})
		}

		if deps.AdminService != nil && deps.JWTManager != nil {
			adminH := NewAdminHandler(deps.AdminService)

			v1.Route("/prodi", func(pr chi.Router) {
				pr.Get("/", adminH.ListProdi)
				pr.Group(func(ar chi.Router) {
					ar.Use(middleware.Authenticated(deps.JWTManager), middleware.AdminOnly)
					ar.Post("/", adminH.CreateProdi)
					ar.Put("/{id}", adminH.UpdateProdi)
					ar.Delete("/{id}", adminH.DeleteProdi)
				})
			})

			v1.Route("/courses", func(cr chi.Router) {
				cr.Get("/", adminH.ListCourses)
				cr.Group(func(ar chi.Router) {
					ar.Use(middleware.Authenticated(deps.JWTManager), middleware.AdminOnly)
					ar.Post("/", adminH.CreateCourse)
					ar.Put("/{id}", adminH.UpdateCourse)
					ar.Delete("/{id}", adminH.DeleteCourse)
				})
			})

			v1.Route("/announcements", func(anr chi.Router) {
				anr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/", adminH.ListAnnouncements)
				anr.Group(func(ar chi.Router) {
					ar.Use(middleware.Authenticated(deps.JWTManager), middleware.AdminOnly)
					ar.Post("/", adminH.CreateAnnouncement)
					ar.Put("/{id}", adminH.UpdateAnnouncement)
					ar.Delete("/{id}", adminH.DeleteAnnouncement)
				})
			})

			v1.Route("/users", func(ur chi.Router) {
				ur.Use(middleware.Authenticated(deps.JWTManager), middleware.AdminOnly)
				ur.Get("/", adminH.ListUsers)
				ur.Post("/", adminH.CreateUser)
				ur.Put("/{id}", adminH.UpdateUser)
				ur.Patch("/{id}/status", adminH.UpdateUserStatus)
				ur.Post("/{id}/reset-password", adminH.ResetUserPassword)
			})
		}

		if deps.CatalogService != nil && deps.JWTManager != nil {
			homeH := NewHomeHandler(deps.CatalogService)
			libraryH := NewLibraryHandler(deps.CatalogService, deps.MaxThesisEbookMB)
			journalH := NewJournalHandler(deps.CatalogService, deps.MaxDefaultUploadMB)
			thesisH := NewThesisHandler(deps.CatalogService, deps.MaxThesisEbookMB)
			downloadH := NewDownloadHandler(deps.CatalogService, deps.MaxDefaultUploadMB)
			bookmarkH := NewBookmarkHandler(deps.CatalogService)

			v1.With(middleware.OptionalAuth(deps.JWTManager)).Get("/home", homeH.Home)
			v1.With(middleware.OptionalAuth(deps.JWTManager)).Get("/search", homeH.Search)

			v1.Route("/library", func(lr chi.Router) {
				lr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/", libraryH.List)
				lr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/{id}", libraryH.Get)
				lr.Group(func(pr chi.Router) {
					pr.Use(middleware.Authenticated(deps.JWTManager), middleware.DosenOrAdmin)
					pr.Post("/", libraryH.Create)
					pr.Put("/{id}", libraryH.Update)
					pr.Delete("/{id}", libraryH.Delete)
				})
			})

			v1.Route("/journals", func(jr chi.Router) {
				jr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/", journalH.List)
				jr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/{id}", journalH.Get)
				jr.With(middleware.OptionalAuth(deps.JWTManager)).Post("/{id}/external-click", journalH.ExternalClick)
				jr.Group(func(pr chi.Router) {
					pr.Use(middleware.Authenticated(deps.JWTManager), middleware.DosenOrAdmin)
					pr.Post("/", journalH.Create)
					pr.Put("/{id}", journalH.Update)
					pr.Delete("/{id}", journalH.Delete)
				})
			})

			v1.Route("/theses", func(tr chi.Router) {
				tr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/", thesisH.List)
				tr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/{id}", thesisH.Get)
				tr.Group(func(pr chi.Router) {
					pr.Use(middleware.Authenticated(deps.JWTManager), middleware.AdminOnly)
					pr.Post("/", thesisH.Create)
					pr.Put("/{id}", thesisH.Update)
					pr.Delete("/{id}", thesisH.Delete)
				})
			})

			v1.Route("/downloads", func(dr chi.Router) {
				dr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/", downloadH.List)
				dr.With(middleware.OptionalAuth(deps.JWTManager)).Get("/{id}", downloadH.Get)
				dr.Group(func(pr chi.Router) {
					pr.Use(middleware.Authenticated(deps.JWTManager), middleware.AdminOnly)
					pr.Post("/", downloadH.Create)
					pr.Put("/{id}", downloadH.Update)
					pr.Delete("/{id}", downloadH.Delete)
				})
			})

			v1.Route("/bookmarks", func(br chi.Router) {
				br.Use(middleware.Authenticated(deps.JWTManager))
				br.Get("/", bookmarkH.List)
				br.Post("/", bookmarkH.Create)
				br.Delete("/{item_type}/{item_id}", bookmarkH.Delete)
			})
		}

		if deps.FileService != nil && deps.JWTManager != nil {
			fileH := NewFileHandler(deps.FileService)
			v1.Route("/files", func(fr chi.Router) {
				fr.Use(middleware.Authenticated(deps.JWTManager))
				fr.Get("/{type}/{id}/preview", fileH.Preview)
				fr.Get("/{type}/{id}/download", fileH.Download)
			})
		}
	})

	return r
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	response.Success(w, r, map[string]string{
		"status": "ok",
	})
}
