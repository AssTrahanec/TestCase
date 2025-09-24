package http

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

func NewRouter(h *SubscriptionHandler) *gin.Engine {
    r := gin.Default()
    api := r.Group("/api/v1")
    api.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
    h.Register(api)
    
    // Swagger UI
    r.GET("/swagger", func(c *gin.Context) {
        c.Header("Content-Type", "text/html")
        c.String(http.StatusOK, `
<!DOCTYPE html>
<html>
<head>
    <title>Subscription Service API</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui.css" />
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-bundle.js"></script>
    <script>
        SwaggerUIBundle({
            url: '/swagger/openapi.yaml',
            dom_id: '#swagger-ui',
            presets: [
                SwaggerUIBundle.presets.apis,
                SwaggerUIBundle.presets.standalone
            ]
        });
    </script>
</body>
</html>
        `)
    })
    
    r.Static("/swagger/openapi.yaml", "./docs/openapi.yaml")
    return r
}
