package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter *rate.Limiter
	seen    time.Time
}

// RateLimit allows each client IP `burst` requests, refilling one every `every`.
// State is in memory, so limits apply per instance. Behind a proxy, configure
// TrustedProxies or every client will appear to share the proxy's IP.
func RateLimit(every time.Duration, burst int) gin.HandlerFunc {
	var (
		mu        sync.Mutex
		visitors  = map[string]*visitor{}
		lastSweep = time.Now()
		// An entry is idle once it has fully refilled; keep it a bit longer to be safe.
		ttl = every*time.Duration(burst) + time.Minute
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		now := time.Now()
		if now.Sub(lastSweep) > time.Minute {
			for k, v := range visitors {
				if now.Sub(v.seen) > ttl {
					delete(visitors, k)
				}
			}
			lastSweep = now
		}
		v, ok := visitors[ip]
		if !ok {
			v = &visitor{limiter: rate.NewLimiter(rate.Every(every), burst)}
			visitors[ip] = v
		}
		v.seen = now
		res := v.limiter.Reserve()
		delay := res.Delay()
		if delay > 0 {
			res.Cancel() // don't consume a token for a rejected request
		}
		mu.Unlock()

		if delay > 0 {
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(delay.Seconds()))))
			apierror.Write(c, http.StatusTooManyRequests, apierror.TooManyRequests, "Too many requests, try again later")
			return
		}
		c.Next()
	}
}
