import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { Layout } from './components/Layout/Layout';
import { Dashboard } from './pages/Dashboard';
import { Projects } from './pages/Projects';
import { Analytics } from './pages/Analytics';
import { Settings } from './pages/Settings';
import { MobileLayout } from './mobile/layouts';
import { MobileDashboard, MobileProjects, MobileAnalytics, MobileSettings } from './mobile/pages';

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<Dashboard />} />
          <Route path="projects" element={<Projects />} />
          <Route path="analytics" element={<Analytics />} />
          <Route path="settings" element={<Settings />} />
        </Route>
        <Route path="/m" element={<MobileLayout />}>
          <Route index element={<MobileDashboard />} />
          <Route path="projects" element={<MobileProjects />} />
          <Route path="analytics" element={<MobileAnalytics />} />
          <Route path="settings" element={<MobileSettings />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
