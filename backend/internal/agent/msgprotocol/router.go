// Package msgprotocol provides message types and serialization for multi-agent collaboration.
package msgprotocol

import (
	"fmt"
	"sync"
)

// TopicHandler is a function that handles messages for a topic
type TopicHandler func(msg map[string]interface{}) error

// Router handles message routing based on topics
type Router struct {
	mu         sync.RWMutex
	subs       map[string][]TopicHandler  // topic -> handlers
	agents     map[string]AgentInfo       // agentID -> AgentInfo
	tenantSubs map[string]map[string]bool // tenantID -> topic -> subscribed
}

// NewRouter creates a new Router
func NewRouter() *Router {
	return &Router{
		subs:       make(map[string][]TopicHandler),
		agents:     make(map[string]AgentInfo),
		tenantSubs: make(map[string]map[string]bool),
	}
}

// Subscribe adds a handler for a topic
func (r *Router) Subscribe(topic string, handler TopicHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.subs[topic] = append(r.subs[topic], handler)
}

// Unsubscribe removes a handler from a topic
func (r *Router) Unsubscribe(topic string, handler TopicHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if handlers, ok := r.subs[topic]; ok {
		newHandlers := make([]TopicHandler, 0, len(handlers))
		for _, h := range handlers {
			// Compare function pointers to find the handler to remove
			if fmt.Sprintf("%p", h) != fmt.Sprintf("%p", handler) {
				newHandlers = append(newHandlers, h)
			}
		}
		if len(newHandlers) == 0 {
			delete(r.subs, topic)
		} else {
			r.subs[topic] = newHandlers
		}
	}
}

// SubscribeTenant subscribes a tenant to a topic
func (r *Router) SubscribeTenant(tenantID, topic string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.tenantSubs[tenantID] == nil {
		r.tenantSubs[tenantID] = make(map[string]bool)
	}
	r.tenantSubs[tenantID][topic] = true
}

// UnsubscribeTenant unsubscribes a tenant from a topic
func (r *Router) UnsubscribeTenant(tenantID, topic string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if topics, ok := r.tenantSubs[tenantID]; ok {
		delete(topics, topic)
	}
}

// RegisterAgent registers an agent with the router
func (r *Router) RegisterAgent(agent AgentInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.agents[agent.ID] = agent
}

// UnregisterAgent unregisters an agent from the router
func (r *Router) UnregisterAgent(agentID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.agents, agentID)
}

// GetAgent returns the agent info for a given agent ID
func (r *Router) GetAgent(agentID string) (AgentInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	agent, ok := r.agents[agentID]
	return agent, ok
}

// ListAgents returns all registered agents
func (r *Router) ListAgents() []AgentInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	agents := make([]AgentInfo, 0, len(r.agents))
	for _, agent := range r.agents {
		agents = append(agents, agent)
	}
	return agents
}

// ListAgentsByTenant returns all registered agents for a tenant
func (r *Router) ListAgentsByTenant(tenantID string) []AgentInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	agents := make([]AgentInfo, 0)
	for _, agent := range r.agents {
		// Filter logic - in a real implementation, agents would have tenantID
		agents = append(agents, agent)
	}
	return agents
}

// GetTopics returns all topics
func (r *Router) GetTopics() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	topics := make([]string, 0, len(r.subs))
	for topic := range r.subs {
		topics = append(topics, topic)
	}
	return topics
}

// GetTenantTopics returns topics for a tenant
func (r *Router) GetTenantTopics(tenantID string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if topics, ok := r.tenantSubs[tenantID]; ok {
		result := make([]string, 0, len(topics))
		for topic := range topics {
			result = append(result, topic)
		}
		return result
	}
	return nil
}

// Route routes a message to appropriate handlers based on topic
func (r *Router) Route(topic string, msg map[string]interface{}) error {
	r.mu.RLock()
	handlers, ok := r.subs[topic]
	r.mu.RUnlock()

	if !ok || len(handlers) == 0 {
		return fmt.Errorf("no handlers for topic: %s", topic)
	}

	var lastErr error
	for _, handler := range handlers {
		if err := handler(msg); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// Publish publishes a message to a topic
func (r *Router) Publish(topic string, msg map[string]interface{}) error {
	return r.Route(topic, msg)
}

// PublishToAgent publishes a message to a specific agent
func (r *Router) PublishToAgent(agentID string, msg map[string]interface{}) error {
	topic := fmt.Sprintf("agent:%s", agentID)
	return r.Publish(topic, msg)
}

// PublishToTenant publishes a message to all agents in a tenant
func (r *Router) PublishToTenant(tenantID string, msg map[string]interface{}) error {
	r.mu.RLock()
	topics, ok := r.tenantSubs[tenantID]
	r.mu.RUnlock()

	if !ok || len(topics) == 0 {
		return fmt.Errorf("no subscriptions for tenant: %s", tenantID)
	}

	var lastErr error
	for topic := range topics {
		if err := r.Publish(topic, msg); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// Broadcast publishes a message to all subscribers
func (r *Router) Broadcast(msg map[string]interface{}) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.subs) == 0 {
		return fmt.Errorf("no subscribers")
	}

	var lastErr error
	for _, handlers := range r.subs {
		for _, handler := range handlers {
			if err := handler(msg); err != nil {
				lastErr = err
			}
		}
	}
	return lastErr
}

// HandlerForMessageType creates a topic handler that filters by message type
func HandlerForMessageType(msgType string, handler TopicHandler) TopicHandler {
	return func(msg map[string]interface{}) error {
		if t, ok := msg["type"].(string); ok && t == msgType {
			return handler(msg)
		}
		return nil
	}
}

// Topic constants for common topics
const (
	TopicTaskAssign   = "task:assign"
	TopicTaskProgress = "task:progress"
	TopicTaskComplete = "task:complete"
	TopicTaskFail     = "task:fail"
	TopicHeartbeat    = "heartbeat"
	TopicRegister     = "register"
	TopicStatusUpdate = "status:update"
	TopicBroadcast    = "broadcast"
	TopicAllAgents    = "agents:all"
)

// GetTopicForMessageType returns the topic for a given message type
func GetTopicForMessageType(msgType string) string {
	switch msgType {
	case MsgTypeTaskAssign:
		return TopicTaskAssign
	case MsgTypeTaskProgress:
		return TopicTaskProgress
	case MsgTypeTaskComplete:
		return TopicTaskComplete
	case MsgTypeTaskFail:
		return TopicTaskFail
	case MsgTypeHeartbeat:
		return TopicHeartbeat
	case MsgTypeRegister:
		return TopicRegister
	case MsgTypeStatusUpdate:
		return TopicStatusUpdate
	default:
		return TopicBroadcast
	}
}
