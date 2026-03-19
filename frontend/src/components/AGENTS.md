# REACT COMPONENTS

**Domain:** UI components - Chat, Layout, MindMap, Report, TestCase

## STRUCTURE
```
frontend/src/components/
├── Chat/                # Chat interface (ChatWindow, MessageBubble, InputArea)
├── Layout/               # App layout (Sidebar, Header, Layout wrapper)
├── MindMap/              # Feature tree visualization (@xyflow/react)
├── Report/                # Test reporting (Summary, TestCaseList, TestCaseDetail)
├── TestCase/              # Test case management (TestCaseList, TestCaseDetail)
└── index.ts              # Component exports
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Chat components | components/Chat/ | ChatWindow, MessageBubble, InputArea |
| Layout components | components/Layout/ | Sidebar, Header, Layout wrapper |
| MindMap component | components/MindMap/ | Node/edge graph visualization |
| Report components | components/Report/ | Summary, views, details |
| TestCase components | components/TestCase/ | List, detail views |

## CONVENTIONS

### Component Patterns
- **Composition**: Parent components compose smaller subcomponents
- **State consumption**: Components use Zustand stores (appStore, websocketStore)
- **Props pattern**: Props for data, callbacks, styling
- **Export pattern**: index.ts barrels for clean API

### Key Components

1. **Chat Module**
   - ChatWindow: Messages list, header, input area
   - MessageBubble: Single message with timestamp
   - InputArea: User input with auto-resize

2. **Layout Module**
   - Layout.tsx: Sidebar + Header + Outlet
   - Header: Search, actions
   - Sidebar: Navigation, icons

3. **MindMap**
   - @xyflow/react for node/edge graph
   - Interactive data structure visualization

4. **Report Module**
   - ReportView: Summary + TestCaseList
   - Summary: KPI cards (pass rate, stats)
   - TestCaseList: Status/priority visuals

5. **TestCase Module**
   - TestCaseList: List with per-item actions
   - TestCaseDetail: Single case with steps, actions

## ANTI-PATTERNS (THIS PROJECT)
- **React 19 / Router 7**: frontend/package.json uses React ^19.2.0 and react-router-dom ^7.13.1 (unreleased/preview versions)
- **Coverage script**: frontend/coverage/sorter.js should be in tools/scripts or ignored

## COMMANDS
```bash
# Frontend development
cd frontend
npm run dev             # Start Vite dev server
npm run lint            # ESLint check
```

## NOTES
- **Component composition**: Clear parent-child relationships (ChatWindow → MessageBubble/InputArea)
- **Layout persistence**: Sidebar and Header provide consistent chrome
- **State management**: Zustand stores (appStore, websocketStore) used across components
- **Export pattern**: index.ts files provide clean module APIs
