package metrics

import "github.com/prometheus/client_golang/prometheus"

var urlsCodeRequests = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "request_url_code",
		Help: "response code counter for url/method",
	},
	[]string{"code", "method", "url"})

var urlsCodeUserAgentRequests = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "request_url_user_agent",
		Help: "response code counter for url/method with user agent",
	},
	[]string{"code", "method", "url", "user_agent"})

var totalSuccessRequests = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "request_total_success",
		Help: "response success rate counter",
	},
	[]string{"code", "state"})

var counterRequests = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "request_total",
	Help: "total counter of requests",
})
