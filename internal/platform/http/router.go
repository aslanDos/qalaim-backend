package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	oapimiddleware "github.com/oapi-codegen/nethttp-middleware"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

// NewRouter builds the root chi.Router with platform middleware, OpenAPI
// validation, JWT authentication, and optional development Swagger UI.
func NewRouter(
	cfg config.Config,
	log *slog.Logger,
	server generated.StrictServerInterface,
	tokenParser middleware.AccessTokenParser,
) (http.Handler, error) {
	swagger, err := generated.GetSwagger()
	if err != nil {
		return nil, err
	}
	// Allow requests regardless of the Host header in local/container environments.
	swagger.Servers = nil

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recover(log))
	r.Use(middleware.Logger(log))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(cfg.HTTP.CORSAllowedOrigins))
	r.Use(middleware.BodyLimit(cfg.HTTP.MaxBodyBytes))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		problem.Write(w, r, problem.NotFound("The requested resource was not found."))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		problem.Write(w, r, problem.MethodNotAllowed("The HTTP method is not allowed for this resource."))
	})

	if cfg.HTTP.SwaggerEnabled {
		r.Get("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(swagger)
		})
		r.Get("/docs", serveSwaggerUI)
		r.Get("/docs/", serveSwaggerUI)
	}

	strictHandler := generated.NewStrictHandlerWithOptions(
		server,
		nil,
		generated.StrictHTTPServerOptions{
			RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				problem.Write(w, r, problem.BadRequest(err.Error()))
			},
			ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				log.ErrorContext(r.Context(), "http handler error",
					slog.String("request_id", middleware.RequestIDFromContext(r.Context())),
					slog.String("error", err.Error()),
				)
				problem.Write(w, r, problem.InternalError())
			},
		},
	)

	r.Group(func(apiRouter chi.Router) {
		apiRouter.Use(oapimiddleware.OapiRequestValidatorWithOptions(swagger, &oapimiddleware.Options{
			Options: openapi3filter.Options{
				AuthenticationFunc: middleware.NewOpenAPIAuthFunc(tokenParser),
			},
			ErrorHandler: func(w http.ResponseWriter, message string, statusCode int) {
				p := problemFromStatus(statusCode, message)
				problem.Write(w, nil, p)
			},
		}))

		generated.HandlerWithOptions(strictHandler, generated.ChiServerOptions{
			BaseRouter: apiRouter,
			ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				problem.Write(w, r, problem.BadRequest(err.Error()))
			},
		})
	})

	return r, nil
}

func problemFromStatus(statusCode int, message string) problem.Problem {
	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return problem.Unauthorized("Authentication is required.")
	case http.StatusNotFound:
		return problem.NotFound("The requested resource was not found.")
	case http.StatusMethodNotAllowed:
		return problem.MethodNotAllowed("The HTTP method is not allowed for this resource.")
	case http.StatusUnsupportedMediaType:
		return problem.UnsupportedMediaType(message)
	case http.StatusRequestEntityTooLarge:
		return problem.RequestTooLarge(message)
	case http.StatusUnprocessableEntity:
		return problem.ValidationFailed(message)
	default:
		return problem.BadRequest(message)
	}
}

func serveSwaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerUIHTML))
}

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Qalaim API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      SwaggerUIBundle({
        url: '/openapi.json',
        dom_id: '#swagger-ui',
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
        layout: 'BaseLayout'
      });
    };
  </script>
</body>
</html>
`
