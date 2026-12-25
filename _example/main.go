package main

import (
	"errors"
	"math/rand"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-contrib/logger"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel/trace"
)

var rxURL = regexp.MustCompile(`^/regexp\d*`)

// main initializes the Gin router, sets up various routes with different logging
// configurations, and starts the server on port 8080. The routes demonstrate
// different ways to use the logger middleware, including logging all requests,
// skipping certain paths, adding custom fields, and using JSON format logs.
//
// Routes:
// - GET /pong: Logs request with default logger settings.
// - GET /ping: Logs request with custom settings, including skipping paths and using UTC time.
// - GET /skip: Logs request but skips logging for the /skip path.
// - GET /regexp1: Logs request but skips logging for paths matching the provided regex.
// - GET /regexp2: Logs request but skips logging for paths matching the provided regex.
// - GET /id: Logs request with custom fields including trace ID, span ID, and a custom request ID.
// - GET /json: Logs request in JSON format.
// - GET /health: Skips logging for the /health path.
// - GET /v1/ping: Skips logging for GET requests in the /v1 group.
// - POST /v1/ping: Logs request for POST requests in the /v1 group.
//
// The server listens on 0.0.0.0:8080.
func main() {
	r := gin.New()

	// Add a logger middleware, which:
	//   - Logs all requests, like a combined access and error log.
	//   - Logs to stdout.
	// r.Use(logger.SetLogger())

	// Example pong request.
	r.GET("/pong", logger.SetLogger(), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example ping request.
	r.GET("/ping", logger.SetLogger(
		logger.WithSkipPath([]string{"/skip"}),
		logger.WithUTC(true),
		logger.WithSkipPathRegexps(rxURL),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example skip path request.
	r.GET("/skip", logger.SetLogger(
		logger.WithSkipPath([]string{"/skip"}),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example skip path request.
	r.GET("/regexp1", logger.SetLogger(
		logger.WithSkipPathRegexps(rxURL),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example skip path request.
	r.GET("/regexp2", logger.SetLogger(
		logger.WithSkipPathRegexps(rxURL),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// add custom fields.
	r.GET("/id", requestid.New(requestid.WithGenerator(func() string {
		return "foobar"
	})), logger.SetLogger(
		logger.WithLogger(func(c *gin.Context, l zerolog.Logger) zerolog.Logger {
			if trace.SpanFromContext(c.Request.Context()).SpanContext().IsValid() {
				l = l.With().
					Str("trace_id", trace.SpanFromContext(c.Request.Context()).SpanContext().TraceID().String()).
					Str("span_id", trace.SpanFromContext(c.Request.Context()).SpanContext().SpanID().String()).
					Logger()
			}

			return l.With().
				Str("id", requestid.Get(c)).
				Str("foo", "bar").
				Str("path", c.Request.URL.Path).
				Logger()
		}),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example of JSON format log
	r.GET("/json", logger.SetLogger(
		logger.WithLogger(func(_ *gin.Context, l zerolog.Logger) zerolog.Logger {
			return l.Output(gin.DefaultWriter).With().Logger()
		}),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example of a custom message to the log
	r.GET("/message", logger.SetLogger(
		logger.WithLogger(func(_ *gin.Context, l zerolog.Logger) zerolog.Logger {
			return l.Output(gin.DefaultWriter).With().Logger()
		}),
		logger.WithMessage("Request ended"),
	), func(c *gin.Context) {
		_ = c.Error(errors.New("some error has occurred here"))
		_ = c.Error(errors.New("and some error has occurred there"))
		c.String(http.StatusBadGateway, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example of specific status levels by http-status-codes
	specificLevels := make(map[int]zerolog.Level)
	specificLevels[429] = zerolog.TraceLevel

	r.GET("/specific-status-levels", logger.SetLogger(
		logger.WithLogger(func(_ *gin.Context, l zerolog.Logger) zerolog.Logger {
			return l.Output(gin.DefaultWriter).With().Logger()
		}),
		logger.WithSpecificLogLevelByStatusCode(specificLevels),
	), func(c *gin.Context) {
		// with http-400 StatusBadRequest, it must follow the normal execution, in this case, the log level is warn
		// c.String(http.StatusBadRequest, "pong 429 "+fmt.Sprint(time.Now().Unix()))

		// with http-429 StatusTooManyRequests, it must follow the specific log level defined for this status code (trace)
		c.String(http.StatusTooManyRequests, "pong 429 "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example of skipper usage
	r.GET("/health", logger.SetLogger(
		logger.WithSkipper(func(c *gin.Context) bool {
			return c.Request.URL.Path == "/health"
		}),
	), func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example of logging data on gin.Context
	r.GET("/context", logger.SetLogger(
		logger.WithContext(func(c *gin.Context, e *zerolog.Event) *zerolog.Event {
			return e.Any("data1", c.MustGet("data1")).Any("data2", c.MustGet("data2"))
		}),
	), func(c *gin.Context) {
		c.Set("data1", rand.Intn(100)) //nolint:gosec // example code, not for security
		c.Set("data2", rand.Intn(100)) //nolint:gosec // example code, not for security
		c.String(http.StatusOK, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Example of skipper usage
	v1 := r.Group("/v1", logger.SetLogger(
		logger.WithSkipper(func(c *gin.Context) bool {
			return c.Request.Method == http.MethodGet
		}),
	))
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.String(http.StatusOK, "pong01 "+strconv.FormatInt(time.Now().Unix(), 10))
		})
		v1.POST("/ping", func(c *gin.Context) {
			c.String(http.StatusOK, "pong02 "+strconv.FormatInt(time.Now().Unix(), 10))
		})
	}

	// Example of WithPathNoQuery usage
	nq := r.Group("/no-query", logger.SetLogger(
		logger.WithPathNoQuery(true),
		logger.WithPathLevel(map[string]zerolog.Level{
			// normally this wouldn't match /no-query/boring?foo, but WithPathNoQuery(true) makes it match
			"/no-query/boring": zerolog.DebugLevel,
		}),
	))
	{
		nq.GET("/boring", func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		})
		nq.GET("/interesting", func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		})
	}

	// Listen and Server in 0.0.0.0:8080
	if err := r.Run(":8080"); err != nil {
		log.Fatal().Msg("can' start server with 8080 port")
	}
}
