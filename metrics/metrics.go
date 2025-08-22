package metrics

import "github.com/prometheus/client_golang/prometheus"

var urlsCodeUserAgentRequests = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "request_url_user_agent",
		Help: "response code counter for url/method with user agent",
	},
	[]string{"code", "method", "url", "user_agent"})

func AddMetrics() {
	prometheus.MustRegister(urlsCodeUserAgentRequests)
}
