package server

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewPgLogMiddleware(dsn string) gin.HandlerFunc {
    db, err := sql.Open("pgx", dsn)
    if err != nil { return func(c *gin.Context) { c.Next() } }
    _ = db.Ping()
    stmt := `INSERT INTO public.http_logs(method,path,status,duration_ms,remote_addr,user_agent,created_at)
             VALUES($1,$2,$3,$4,$5,$6, NOW())`
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        dur := time.Since(start).Milliseconds()
        ua := c.Request.UserAgent()
        ra := c.ClientIP()
        _, _ = db.Exec(stmt, c.Request.Method, c.Request.URL.Path, c.Writer.Status(), dur, ra, ua)
    }
}
