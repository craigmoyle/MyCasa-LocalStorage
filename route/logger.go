package route

import (
	"io"
	"os"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/labstack/echo/v4"
	echo_middleware "github.com/labstack/echo/v4/middleware"
)

var logOutput io.Writer // seam for tests; nil means stdout

// Echo's and gin's default loggers write the whole request URI, and callers may put the login token in it
// (`?token=`: WebSockets, Socket.IO, image URLs), so it ended up in the journal.
// This logs ${path} (no query) and, as a second line of defence, redacts the value of any secret-looking
// `name=value` that is left (a `;token=x` path parameter, an error message that echoes the URI).
const logFormat = `{"time":"${time_rfc3339_nano}","id":"${id}","remote_ip":"${remote_ip}","host":"${host}",` +
	`"method":"${method}","path":"${path}","user_agent":"${user_agent}","status":${status},"error":"${error}",` +
	`"latency":${latency},"latency_human":"${latency_human}","bytes_in":${bytes_in},"bytes_out":${bytes_out}}` + "\n"

var secretValue = regexp.MustCompile(`(?i)\b((?:access_|refresh_|api_?)?(?:token|key)|password|passwd|pwd|secret|authorization)=[^&;"\\\s]*`)

// a query string that an error message echoes back is dropped whole, whatever the encoding of its names.
var queryString = regexp.MustCompile(`\?[^"\\\s]+`)

type redactWriter struct{ w io.Writer }

// Echo writes a whole line per request, so a secret cannot be split across writes.
func (r redactWriter) Write(p []byte) (int, error) {
	n := len(p)
	p = secretValue.ReplaceAll(queryString.ReplaceAll(p, []byte("?REDACTED")), []byte("${1}=REDACTED"))
	if _, err := r.w.Write(p); err != nil {
		return 0, err
	}
	return n, nil
}

func requestLogger(out io.Writer) echo.MiddlewareFunc {
	if out == nil {
		out = os.Stdout
	}
	return echo_middleware.LoggerWithConfig(echo_middleware.LoggerConfig{Format: logFormat, Output: redactWriter{out}})
}

// gin's default line has the query in it; the same redaction applies to it.
func ginLogger(out io.Writer) gin.HandlerFunc {
	if out == nil {
		out = os.Stdout
	}
	return gin.LoggerWithWriter(redactWriter{out})
}
