// Package graphql merangkai server GraphQL: skema hasil gqlgen, directive peran, dan penyaji galat.
package graphql

import (
	"context"
	"errors"
	"log"
	"net/http"

	"desaku/app/graphql/generated"
	"desaku/app/graphql/resolvers"
	"desaku/app/http/middleware"
	"desaku/app/services"
	"desaku/app/support"

	gqlgraphql "github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Kode galat di extensions.code — klien cukup memeriksa ini, bukan teks pesan.
const (
	CodeUnauthenticated = "UNAUTHENTICATED"
	CodeForbidden       = "FORBIDDEN"
	CodeNotFound        = "NOT_FOUND"
	CodeValidation      = "VALIDATION"
	CodeBusinessRule    = "BUSINESS_RULE"
	CodeRateLimited     = "RATE_LIMITED"
	CodeInternal        = "INTERNAL"
)

func gqlError(code, message string, ext map[string]any) *gqlerror.Error {
	e := &gqlerror.Error{Message: message, Extensions: map[string]any{"code": code}}
	for k, v := range ext {
		e.Extensions[k] = v
	}
	return e
}

// directives = penjaga akses di skema (padanan middleware auth/verified.resident/admin.role di Laravel).
func directives() generated.DirectiveRoot {
	return generated.DirectiveRoot{
		Auth: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
			if middleware.UserFrom(ctx) == nil {
				return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil)
			}
			return next(ctx)
		},
		Verified: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
			u := middleware.UserFrom(ctx)
			if u == nil {
				return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil)
			}
			if !u.IsVerified() {
				return nil, gqlError(CodeForbidden, "Akun Anda belum diverifikasi admin desa.", nil)
			}
			return next(ctx)
		},
		Staff: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
			u := middleware.UserFrom(ctx)
			if u == nil {
				return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil)
			}
			if !u.IsStaff() {
				return nil, gqlError(CodeForbidden, "Anda tidak memiliki akses ke fitur ini.", nil)
			}
			return next(ctx)
		},
		Admin: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
			u := middleware.UserFrom(ctx)
			if u == nil {
				return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil)
			}
			if !u.HasFullAccess() {
				return nil, gqlError(CodeForbidden, "Anda tidak memiliki akses ke fitur ini.", nil)
			}
			return next(ctx)
		},
		SuperAdmin: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
			u := middleware.UserFrom(ctx)
			if u == nil {
				return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil)
			}
			if !u.IsSuperAdmin() {
				return nil, gqlError(CodeForbidden, "Hanya Super Admin yang dapat membuka fitur ini.", nil)
			}
			return next(ctx)
		},
	}
}

// presentError menerjemahkan galat Go ke galat GraphQL berkode. Galat tak dikenal tidak dibocorkan ke klien.
func presentError(ctx context.Context, err error) *gqlerror.Error {
	var gerr *gqlerror.Error
	if errors.As(err, &gerr) && gerr.Extensions != nil && gerr.Extensions["code"] != nil {
		return gerr // sudah berkode (directive)
	}
	var verr *support.ValidationError
	var berr *support.BusinessError
	switch {
	case errors.As(err, &verr):
		out := gqlError(CodeValidation, verr.Error(), map[string]any{"fields": verr.Errors})
		return withPath(out, gerr)
	case errors.As(err, &berr):
		code := CodeBusinessRule
		switch berr.Status {
		case http.StatusUnauthorized:
			code = CodeUnauthenticated
		case http.StatusTooManyRequests:
			code = CodeRateLimited
		}
		return withPath(gqlError(code, berr.Message, nil), gerr)
	case errors.Is(err, services.ErrNotFound):
		return withPath(gqlError(CodeNotFound, "Data tidak ditemukan.", nil), gerr)
	case errors.Is(err, services.ErrUnauthenticated):
		return withPath(gqlError(CodeUnauthenticated, "Unauthenticated.", nil), gerr)
	case errors.Is(err, services.ErrForbidden):
		return withPath(gqlError(CodeForbidden, err.Error(), nil), gerr)
	}
	// galat validasi skema/parsing dari gqlgen sendiri (query salah): teruskan apa adanya
	if gerr != nil && gerr.Err == nil {
		return gerr
	}
	log.Printf("graphql: galat internal: %v", err)
	return withPath(gqlError(CodeInternal, "Terjadi gangguan pada server. Coba lagi nanti.", nil), gerr)
}

func withPath(e, from *gqlerror.Error) *gqlerror.Error {
	if from != nil {
		e.Path = from.Path
		e.Locations = from.Locations
	}
	return e
}

type Options struct {
	Limits        *middleware.Limits
	Introspection bool  // true saat playground aktif (non-produksi)
	MaxUploadMB   int64 // batas total satu permintaan multipart
}

// NewHandler membangun http.Handler GraphQL.
func NewHandler(svc *services.Services, opt Options) http.Handler {
	schema := generated.NewExecutableSchema(generated.Config{
		Resolvers:  &resolvers.Resolver{S: svc, L: opt.Limits},
		Directives: directives(),
	})
	srv := handler.New(schema)
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{MaxUploadSize: opt.MaxUploadMB << 20, MaxMemory: 32 << 20})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](200))
	if opt.Introspection {
		srv.Use(extension.Introspection{})
	}
	srv.Use(extension.FixedComplexityLimit(500)) // cegah query terlalu mahal
	srv.SetErrorPresenter(presentError)
	srv.SetRecoverFunc(func(ctx context.Context, p any) error {
		log.Printf("graphql: panic: %v", p)
		return gqlError(CodeInternal, "Terjadi gangguan pada server. Coba lagi nanti.", nil)
	})
	return srv
}
