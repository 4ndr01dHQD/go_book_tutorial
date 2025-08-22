package metrics

import (
	"github.com/gin-gonic/gin"
	"regexp"
	"strconv"
)

func PrometheusMiddleware(context *gin.Context) {
	context.Next()
	statusCode := context.Writer.Status()
	userAgent := context.Request.UserAgent()
	if context.FullPath() == "/metrics" {
		return
	}
	browserRegex := regexp.MustCompile(`(Mozilla|Chrome|Safari|Firefox|Opera|Edge|IEMobile|Trident)`)

	if userAgent == "py_cmdb_client" {
		urlsCodeUserAgentRequests.WithLabelValues(strconv.Itoa(statusCode), context.Request.Method, context.FullPath(), "py_cmdb_client").Inc()
	} else if browserRegex.MatchString(userAgent) {
		urlsCodeUserAgentRequests.WithLabelValues(strconv.Itoa(statusCode), context.Request.Method, context.FullPath(), "browser").Inc()
	} else {
		urlsCodeUserAgentRequests.WithLabelValues(strconv.Itoa(statusCode), context.Request.Method, context.FullPath(), userAgent).Inc()
	}
}
