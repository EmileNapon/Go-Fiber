package middleware 
import ( 
	"fmt" 
	"time" 
	"github.com/gofiber/fiber/v2" 
) 


func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Exécute le handler / middleware suivant
		err := c.Next()

		// Infos de la requête / réponse

		method := c.Method()
		path := c.Path()
		status := c.Response().StatusCode()
		ip := c.IP()
		ua := c.Get("User-Agent")
		duration := time.Since(start)
		
		fmt.Printf(
			"%s %s | %d | %s | %s | %v\n",
			method, path, status, ip, ua, duration,
		)
		return err
	}
}

// GET /api/users | 200 | 192.168.1.10 | Mozilla/5.0 (Windows NT 10.0) | 4.8ms
