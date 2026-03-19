
import { MobileCard } from '../components/MobileCard';

export function MobileProjects() {
  const projects = [
    { id: 1, name: 'E2E Testing', tests: 45, status: 'active' },
    { id: 2, name: 'API Integration', tests: 32, status: 'active' },
    { id: 3, name: 'Performance', tests: 18, status: 'paused' },
  ];

  return (
    <div className="p-4 space-y-4">
      {projects.map((project) => (
        <MobileCard key={project.id} onClick={() => {}}>
          <div className="flex items-center justify-between">
            <div>
              <h3 className="font-medium text-gray-900">{project.name}</h3>
              <p className="text-sm text-gray-500">{project.tests} test cases</p>
            </div>
            <span
              className={`px-2 py-1 text-xs font-medium rounded-full ${
                project.status === 'active'
                  ? 'bg-green-100 text-green-700'
                  : 'bg-gray-100 text-gray-700'
              }`}
            >
              {project.status}
            </span>
          </div>
        </MobileCard>
      ))}
    </div>
  );
}
