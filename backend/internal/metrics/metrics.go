// Package metrics provides Prometheus metrics for the test-agent backend.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPRequestsTotal is a counter for total HTTP requests.
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestDuration is a histogram for HTTP request duration.
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// HTTPActiveConnections is a gauge for active HTTP connections.
	HTTPActiveConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_active_connections",
			Help: "Number of active HTTP connections",
		},
	)

	// WebSocketConnectionsTotal is a counter for total WebSocket connections.
	WebSocketConnectionsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "websocket_connections_total",
			Help: "Total number of WebSocket connections",
		},
	)

	// WebSocketActiveConnections is a gauge for active WebSocket connections.
	WebSocketActiveConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "websocket_active_connections",
			Help: "Number of active WebSocket connections",
		},
	)

	// AgentTasksTotal is a counter for total agent tasks.
	AgentTasksTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "agent_tasks_total",
			Help: "Total number of agent tasks",
		},
		[]string{"status"},
	)

	// AgentTaskDuration is a histogram for agent task duration.
	AgentTaskDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "agent_task_duration_seconds",
			Help:    "Agent task duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
	)

	// TestCasesTotal is a counter for total test cases.
	TestCasesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "test_cases_total",
			Help: "Total number of test cases",
		},
		[]string{"status"},
	)

	// TestExecutionDuration is a histogram for test execution duration.
	TestExecutionDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "test_execution_duration_seconds",
			Help:    "Test execution duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
	)

	// ChannelMessagesTotal is a counter for total channel messages.
	ChannelMessagesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "channel_messages_total",
			Help: "Total number of channel messages",
		},
		[]string{"channel", "direction"},
	)

	// AutomationToolCallsTotal is a counter for total automation tool calls.
	AutomationToolCallsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "automation_tool_calls_total",
			Help: "Total number of automation tool calls (Playwright, Appium, ADB)",
		},
		[]string{"tool", "status"},
	)

	// AutomationToolCallDuration is a histogram for automation tool call duration.
	AutomationToolCallDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "automation_tool_call_duration_seconds",
			Help:    "Automation tool call duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"tool"},
	)
)

// RecordRequest records an HTTP request with method, path, status and duration.
func RecordRequest(method, path string, status int, duration float64) {
	HTTPRequestsTotal.WithLabelValues(method, path, statusToString(status)).Inc()
	HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
}

// RecordWebSocketConnection records a new WebSocket connection.
func RecordWebSocketConnection() {
	WebSocketConnectionsTotal.Inc()
	WebSocketActiveConnections.Inc()
}

// RecordWebSocketDisconnection records a WebSocket disconnection.
func RecordWebSocketDisconnection() {
	WebSocketActiveConnections.Dec()
}

// RecordAgentTask records an agent task with status.
func RecordAgentTask(status string) {
	AgentTasksTotal.WithLabelValues(status).Inc()
}

// RecordAgentTaskDuration records an agent task duration.
func RecordAgentTaskDuration(duration float64) {
	AgentTaskDuration.Observe(duration)
}

// RecordTestCase records a test case with status.
func RecordTestCase(status string) {
	TestCasesTotal.WithLabelValues(status).Inc()
}

// RecordTestExecutionDuration records a test execution duration.
func RecordTestExecutionDuration(duration float64) {
	TestExecutionDuration.Observe(duration)
}

// RecordChannelMessage records a channel message.
func RecordChannelMessage(channel, direction string) {
	ChannelMessagesTotal.WithLabelValues(channel, direction).Inc()
}

// RecordAutomationToolCall records an automation tool call.
func RecordAutomationToolCall(tool, status string) {
	AutomationToolCallsTotal.WithLabelValues(tool, status).Inc()
}

// RecordAutomationToolCallDuration records an automation tool call duration.
func RecordAutomationToolCallDuration(tool string, duration float64) {
	AutomationToolCallDuration.WithLabelValues(tool).Observe(duration)
}

// statusToString converts HTTP status code to string.
func statusToString(status int) string {
	switch {
	case status >= 500:
		return "5xx"
	case status >= 400:
		return "4xx"
	case status >= 300:
		return "3xx"
	case status >= 200:
		return "2xx"
	default:
		return "other"
	}
}
