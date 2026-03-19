# FRONTEND

**Domain:** React frontend with Vite, TypeScript, Tailwind CSS, Zustand state management

## STRUCTURE
```
frontend/
├── src/
│   ├── components/       # UI components (Chat, Layout, MindMap, Report, TestCase)
│   ├── pages/            # Route pages (Dashboard, Projects, Analytics, Settings)
│   ├── mobile/            # Mobile-specific pages & components
│   ├── stores/            # Zustand state management
│   ├── api/               # WebSocket client
│   ├── main.tsx           # Entry point
│   └── ...
├── package.json
├── vite.config.ts
├── playwright.config.ts
└── Dockerfile
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| React entry | src/main.tsx | Vite/React bootstrap |
| API client | src/api/ | WebSocket integration (websocket.ts, websocketStore) |
| State stores | src/stores/ | Zustand stores (appStore, websocketStore) |
| Frontend components | src/components/ | Chat, Layout, MindMap, Report, TestCase |
| Tests | tests/ | Playwright E2E tests (*.spec.ts) |

## CONVENTIONS

### React Frontend
- **TypeScript**: Strict mode enabled, composite project (tsconfig.app.json + tsconfig.node.json)
- **State management**: Zustand stores (not Redux)
- **Routing**: react-router-dom v7 (NOTE: Future version, verify compatibility)
- **Testing**: Playwright E2E tests (*.spec.ts) in frontend/tests/
- **Styling**: Tailwind CSS v4.2.1 with PostCSS
- **Linting**: ESLint with TypeScript + React plugins (eslint.config.js)

### Key Architectural Patterns

1. **Component Composition**
   - ChatWindow composes header, messages list, InputArea
   - MessageBubble encapsulates single message rendering
   - Layout.tsx delegates chrome (Sidebar + Header) to Outlet
   - ReportView composes Summary + TestCaseList
   - MindMap uses @xyflow/react for node/edge visualization

2. **State Management**
   - App-level state: appStore (user, auth, sidebar)
   - WebSocket state: websocketStore (connection, messages, reconnect)
   - Store pattern: create/use via Zustand hooks

3. **Routing Strategy**
   - App.tsx defines nested routes (Layout, Dashboard, Projects, etc.)
   - Mobile layout route at "/m" with separate pages
   - Outlet in Layout renders nested page content

4. **API Integration**
   - WebSocket-based communication (not HTTP fetch)
   - websocket.ts: WebSocket client with heartbeat, reconnect
   - websocketStore: Zustand store for connection state
   - Types: API contracts (RequestMessage, ResponseMessage)

5. **Testing Patterns**
   - Playwright E2E tests in tests/ directory
   - *.spec.ts naming convention
   - beforeEach hooks for setup
   - describe blocks for test organization

## ANTI-PATTERNS (THIS PROJECT)
- **React 19 / Router 7**: frontend/package.json uses React ^19.2.0 and react-router-dom ^7.13.1 (unreleased/preview versions)
- **Coverage script**: frontend/coverage/sorter.js should be in tools/scripts or ignored
- **Electron scripts**: Frontend has build:win/mac/linux scripts for Electron packaging, but frontend served via nginx in Dockerfile - clarify if needed

## COMMANDS
```bash
# Frontend
npm run dev             # Development server (Vite)
npm run build           # Production build
npm run test            # Vitest unit tests
npm run test:e2e        # Playwright E2E tests
npm run lint            # ESLint

# Docker
docker build -t frontend  # Build image
docker run -p 80:80          # Serve via nginx
```

## NOTES
- **WebSocket API**: Frontend uses WebSocket for real-time communication with backend, not HTTP fetch
- **State stores**: Zustand provides simple, type-safe state management without Redux
- **Component modularity**: Clear separation of concerns (Layout chrome vs. page content)
- **Test frameworks**: Vitest for unit tests, Playwright for E2E tests
- **Routing**: Nested routes with Layout wrapper using React Router Outlet
