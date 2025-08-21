package metrics

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"strconv"
)

func PrometheusMiddleware(context *gin.Context) {
	context.Next()
	statusCode := context.Writer.Status()
	userAgent := context.Request.UserAgent()
	if context.FullPath() == "/metrics" {
		return
	}
	counterRequests.Inc()
	if statusCode >= 200 && statusCode < 300 {
		totalSuccessRequests.WithLabelValues(strconv.Itoa(statusCode), "success").Inc()
	} else {
		totalSuccessRequests.WithLabelValues(strconv.Itoa(statusCode), "error").Inc()
	}
	if userAgent == "py_cmdb_client" {
		urlsCodeUserAgentRequests.WithLabelValues(strconv.Itoa(statusCode), context.Request.Method, context.FullPath(), "py_cmdb_client").Inc()
	} else {
		urlsCodeUserAgentRequests.WithLabelValues(strconv.Itoa(statusCode), context.Request.Method, context.FullPath(), "other").Inc()
	}
	urlsCodeRequests.WithLabelValues(strconv.Itoa(statusCode), context.Request.Method, context.FullPath()).Inc()
}
func PrometheusHandler() gin.HandlerFunc {
	h := promhttp.Handler()
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func Init() {
	prometheus.MustRegister(urlsCodeRequests, totalSuccessRequests, counterRequests, urlsCodeUserAgentRequests)
	elapsed := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gogrinder_elapsed_ms",
		Help: "Current time elapsed of gogrinder teststep",
	}, []string{"teststep", "user", "iteration", "timestamp"})
	prometheus.MustRegister(elapsed)
	prometheus.Unregister(collectors.NewGoCollector())
}
